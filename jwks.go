package scalekit

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-jose/go-jose/v4"
	"golang.org/x/sync/singleflight"
)

const (
	// jwksCacheTTL is how long a fetched key set is used before the next
	// validation refreshes it.
	jwksCacheTTL = 10 * time.Minute

	// jwksRefetchCooldown is the minimum time between two fetches of the key
	// set once a set is cached, whatever triggered them (TTL expiry or a token
	// with an unknown key ID) and whether they succeeded or failed. It stops a
	// flood of tokens with random key IDs, or an unreachable endpoint, from
	// turning every validation into a request.
	jwksRefetchCooldown = 30 * time.Second

	// maxJwksBodyBytes caps how much of the JWKS response is read.
	maxJwksBodyBytes = 1 << 20
)

// jwksSnapshot is an immutable key set together with the time it was fetched.
// It is replaced as a whole, never modified in place.
type jwksSnapshot struct {
	set       *jose.JSONWebKeySet
	fetchedAt time.Time
}

// now returns the client's clock, defaulting to time.Now.
func (c *coreClient) now() time.Time {
	if c.clock != nil {
		return c.clock()
	}
	return time.Now()
}

// jwksFetchAllowed reports whether the cooldown since the last fetch attempt
// has passed.
func (c *coreClient) jwksFetchAllowed(now time.Time) bool {
	last := c.lastJwksAttempt.Load()
	return last == nil || now.Sub(*last) >= jwksRefetchCooldown
}

// currentJwks returns the cached key set, refreshing it when it is older than
// jwksCacheTTL.
//
// With no cached set, every caller waits for the shared fetch and a failure is
// returned, as before key refresh existed. With a cached set, only the caller
// that starts the scheduled refresh waits for it, and only until its ctx is
// done; every other caller gets the cached set at once. A failed refresh keeps
// serving the cached set, and the fetch is retried once the cooldown has
// passed.
func (c *coreClient) currentJwks(ctx context.Context) (*jwksSnapshot, error) {
	snap := c.jwks.Load()
	if snap == nil {
		return c.fetchJwksShared(ctx, nil, false)
	}
	now := c.now()
	if now.Sub(snap.fetchedAt) < jwksCacheTTL || !c.jwksFetchAllowed(now) {
		return snap, nil
	}
	// The cooldown is the main gate: once a fetch has started, it turns other
	// callers away for 30 seconds. The flag closes the window between this
	// cooldown check and the fetch recording its start, so that only one
	// caller starts (and waits for) the scheduled refresh.
	if !c.jwksRefreshing.CompareAndSwap(false, true) {
		return snap, nil
	}
	defer c.jwksRefreshing.Store(false)
	fresh, err := c.fetchJwksShared(ctx, snap, true)
	if err != nil {
		// Intentional fallback: the keys were valid when fetched, and failing
		// every validation while the endpoint is unreachable would break
		// callers that work today. The fetch is retried after the cooldown.
		// This also covers the starter's ctx ending first: the shared fetch
		// carries on and stores its result for later callers.
		return snap, nil
	}
	return fresh, nil
}

// refetchJwksForKid refreshes the key set because a token named a key ID that
// seen does not contain. It returns seen unchanged, without a request, while
// the cooldown is running. A caller that arrives while a fetch is in flight
// waits for its result, but returns ctx.Err() as soon as ctx is done. The
// cooldown is checked inside the shared fetch, so such a caller is not turned
// away by the cooldown that fetch has just started.
func (c *coreClient) refetchJwksForKid(ctx context.Context, seen *jwksSnapshot) (*jwksSnapshot, error) {
	if cur := c.jwks.Load(); cur != nil && cur != seen {
		return cur, nil
	}
	return c.fetchJwksShared(ctx, seen, true)
}

// fetchJwksShared fetches the key set and stores it. Concurrent calls share a
// single request, which runs without the callers' cancellation so that one
// caller giving up does not fail the others. seen is the snapshot the caller
// found wanting (nil when nothing is cached); if another caller has already
// replaced it, or the cooldown is still running, no request is made. A fetch
// that fails, including one that yields no usable key, never replaces the
// cached set. When honourCtx is true the caller stops waiting once ctx is done
// and gets ctx.Err(); the shared fetch carries on for the others.
func (c *coreClient) fetchJwksShared(ctx context.Context, seen *jwksSnapshot, honourCtx bool) (*jwksSnapshot, error) {
	ch := c.jwksGroup.DoChan("jwks", func() (any, error) {
		if cur := c.jwks.Load(); cur != nil && cur != seen {
			return cur, nil
		}
		if seen != nil && !c.jwksFetchAllowed(c.now()) {
			return seen, nil
		}
		started := c.now()
		c.lastJwksAttempt.Store(&started)
		set, err := c.fetchJwks(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		snap := &jwksSnapshot{set: set, fetchedAt: c.now()}
		c.jwks.Store(snap)
		return snap, nil
	})
	var res singleflight.Result
	if honourCtx {
		select {
		case res = <-ch:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	} else {
		res = <-ch
	}
	if res.Err != nil {
		return nil, res.Err
	}
	snap, ok := res.Val.(*jwksSnapshot)
	if !ok {
		return nil, errors.New("internal: unexpected JWKS result type")
	}
	return snap, nil
}

// fetchJwks requests the environment's key set and returns its usable keys.
func (c *coreClient) fetchJwks(ctx context.Context) (*jose.JSONWebKeySet, error) {
	request, err := http.NewRequestWithContext(ctx,
		http.MethodGet,
		fmt.Sprintf("%s/%s", c.envUrl, jwksEndpoint),
		nil,
	)
	if err != nil {
		return nil, err
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	// Close errors are intentionally ignored; the response body is fully consumed or discarded below.
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, httpErrorFromResponse(response, "failed to fetch JWKS")
	}
	return parseJwks(io.LimitReader(response.Body, maxJwksBodyBytes))
}

// parseJwks decodes a JWKS document key by key and keeps only RSA public keys
// usable for RS256 signatures. An entry that cannot be decoded or used (an
// unknown or non-RSA key type, a private key, missing fields, a "use" other
// than "sig" or an "alg" other than "RS256") is skipped instead of failing
// the whole set. It returns ErrJwksEmptyKeySet when no usable key remains.
func parseJwks(r io.Reader) (*jose.JSONWebKeySet, error) {
	var raw struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, err
	}
	set := &jose.JSONWebKeySet{Keys: make([]jose.JSONWebKey, 0, len(raw.Keys))}
	for _, entry := range raw.Keys {
		var key jose.JSONWebKey
		if err := key.UnmarshalJSON(entry); err != nil {
			continue
		}
		if usableSigningKey(key) {
			set.Keys = append(set.Keys, key)
		}
	}
	if len(set.Keys) == 0 {
		return nil, ErrJwksEmptyKeySet
	}
	return set, nil
}

// usableSigningKey reports whether key is an RSA public key with a key ID
// that may verify RS256 signatures.
func usableSigningKey(key jose.JSONWebKey) bool {
	if _, ok := key.Key.(*rsa.PublicKey); !ok {
		return false
	}
	if key.KeyID == "" || !key.Valid() {
		return false
	}
	if key.Use != "" && key.Use != "sig" {
		return false
	}
	return key.Algorithm == "" || key.Algorithm == string(jose.RS256)
}

// validateTokenWithRefresh validates token like ValidateToken, using the
// client's key cache. When the token names a key ID the cache does not hold,
// the key set is fetched again (subject to the cooldown) before the token is
// rejected with jose.ErrJWKSKidNotFound. If that fetch fails, or ctx is done
// while waiting for it, the returned error matches both
// jose.ErrJWKSKidNotFound and the fetch error (or ctx.Err()).
func validateTokenWithRefresh[T any](ctx context.Context, token string, c *coreClient) (*T, error) {
	if token == "" {
		// Join ErrTokenRequired with ErrTokenValidationFailed so callers can rely on either
		// sentinel when handling empty tokens, preserving backward compatibility.
		return nil, errors.Join(ErrTokenRequired, ErrTokenValidationFailed)
	}
	snap, err := c.currentJwks(ctx)
	if err != nil {
		return nil, err
	}
	jws, err := jose.ParseSigned(token, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return nil, err
	}
	if kid := signingKeyID(jws); kid != "" && len(snap.set.Key(kid)) == 0 {
		refreshed, err := c.refetchJwksForKid(ctx, snap)
		if err != nil {
			return nil, fmt.Errorf("%w: refresh signing keys: %w", jose.ErrJWKSKidNotFound, err)
		}
		snap = refreshed
	}
	return verifyAndDecodeClaims[T](jws, snap.set)
}

// signingKeyID returns the key ID from the token's first signature header.
func signingKeyID(jws *jose.JSONWebSignature) string {
	if len(jws.Signatures) == 0 {
		return ""
	}
	return jws.Signatures[0].Header.KeyID
}
