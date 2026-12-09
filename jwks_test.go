package scalekit

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeClock is a manually advanced clock for cache TTL and cooldown tests.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
}

// testSigningKey is an RSA key pair with a key ID.
type testSigningKey struct {
	kid  string
	priv *rsa.PrivateKey
}

var (
	testKeysOnce sync.Once
	testKeyPool  []*rsa.PrivateKey
)

// newTestSigningKey returns one of three pre-generated RSA keys (index 0-2)
// under the given key ID, so tests do not pay for key generation each time.
func newTestSigningKey(t *testing.T, index int, kid string) testSigningKey {
	t.Helper()
	testKeysOnce.Do(func() {
		for range 3 {
			k, err := rsa.GenerateKey(rand.Reader, 2048)
			if err != nil {
				panic(err)
			}
			testKeyPool = append(testKeyPool, k)
		}
	})
	return testSigningKey{kid: kid, priv: testKeyPool[index]}
}

func (k testSigningKey) publicJWK() map[string]any {
	jwk := jose.JSONWebKey{Key: &k.priv.PublicKey, KeyID: k.kid, Algorithm: string(jose.RS256), Use: "sig"}
	b, err := jwk.MarshalJSON()
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return m
}

// sign returns a compact JWS over claims with an exp one hour ahead.
func (k testSigningKey) sign(t *testing.T, alg jose.SignatureAlgorithm) string {
	t.Helper()
	opts := &jose.SignerOptions{}
	if k.kid != "" {
		opts = opts.WithHeader("kid", k.kid)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: k.priv}, opts)
	require.NoError(t, err)
	payload, err := json.Marshal(map[string]any{"sub": "user_1", "exp": time.Now().Add(time.Hour).Unix()})
	require.NoError(t, err)
	jws, err := signer.Sign(payload)
	require.NoError(t, err)
	token, err := jws.CompactSerialize()
	require.NoError(t, err)
	return token
}

// jwksServer serves a swappable JWKS document and counts requests.
type jwksServer struct {
	*httptest.Server
	mu      sync.Mutex
	keys    []any
	status  int
	hits    atomic.Int32
	hitCh   chan struct{}
	gate    chan struct{}
	rawBody string
	idToken string
}

func newJwksServer(t *testing.T, keys ...any) *jwksServer {
	t.Helper()
	s := &jwksServer{keys: keys, status: http.StatusOK, hitCh: make(chan struct{}, 1024)}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/"+tokenEndpoint {
			s.mu.Lock()
			idToken := s.idToken
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"id_token": idToken, "access_token": "at", "expires_in": 3600})
			return
		}
		if r.URL.Path != "/"+jwksEndpoint {
			http.NotFound(w, r)
			return
		}
		s.hits.Add(1)
		select {
		case s.hitCh <- struct{}{}:
		default:
		}
		s.mu.Lock()
		keys, status, gate, raw := s.keys, s.status, s.gate, s.rawBody
		s.mu.Unlock()
		if gate != nil {
			<-gate
		}
		if status != http.StatusOK {
			http.Error(w, "unavailable", status)
			return
		}
		if raw != "" {
			_, _ = w.Write([]byte(raw))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *jwksServer) setKeys(keys ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = keys
}

func (s *jwksServer) setStatus(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

// holdRequests makes JWKS requests block, after they are counted and
// signalled on hitCh, until the returned release function is called. released
// reports whether release has been called. Release also runs at cleanup.
func (s *jwksServer) holdRequests(t *testing.T) (release func(), released func() bool) {
	t.Helper()
	gate := make(chan struct{})
	var done atomic.Bool
	var once sync.Once
	release = func() {
		once.Do(func() {
			done.Store(true)
			close(gate)
		})
	}
	s.mu.Lock()
	s.gate = gate
	s.mu.Unlock()
	t.Cleanup(release)
	return release, done.Load
}

// await returns the value from ch, failing the test if it takes longer than
// 5 seconds, which only happens when a caller waits on a held request.
func await[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

func (s *jwksServer) setIDToken(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idToken = token
}

// waitForHit blocks until the server has received a JWKS request.
func (s *jwksServer) waitForHit(t *testing.T) {
	t.Helper()
	select {
	case <-s.hitCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for a JWKS request")
	}
}

func (s *jwksServer) setRawBody(body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rawBody = body
}

func newTestCoreClient(t *testing.T, srv *jwksServer) (*coreClient, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	c := newCoreClient(srv.URL, "client_id", "client_secret")
	c.clock = clock.Now
	return c, clock
}

func validate(c *coreClient, token string) error {
	return validateCtx(context.Background(), c, token)
}

func validateCtx(ctx context.Context, c *coreClient, token string) error {
	_, err := validateTokenWithRefresh[Claims](ctx, token, c)
	return err
}

func TestJwksRotatedKeyIsFetched(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)

	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))
	assert.EqualValues(t, 1, srv.hits.Load())

	srv.setKeys(k1.publicJWK(), k2.publicJWK())
	clock.Advance(jwksRefetchCooldown)
	assert.NoError(t, validate(c, k2.sign(t, jose.RS256)), "token signed with the new key validates without a restart")
	assert.EqualValues(t, 2, srv.hits.Load())

	assert.NoError(t, validate(c, k1.sign(t, jose.RS256)), "old key still listed stays trusted")
	assert.EqualValues(t, 2, srv.hits.Load(), "known kid uses the cache")
}

func TestJwksUnknownKidRefetchIsRateLimited(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))

	clock.Advance(jwksRefetchCooldown)
	for i := range 100 {
		forged := newTestSigningKey(t, 2, fmt.Sprintf("random_%d", i))
		err := validate(c, forged.sign(t, jose.RS256))
		require.Error(t, err)
		assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	}
	assert.EqualValues(t, 2, srv.hits.Load(), "at most one forced refetch per cooldown")

	clock.Advance(jwksRefetchCooldown)
	err := validate(c, newTestSigningKey(t, 2, "random_again").sign(t, jose.RS256))
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.EqualValues(t, 3, srv.hits.Load(), "a new refetch is allowed after the cooldown")
}

func TestJwksUnknownKidRightAfterFetchDoesNotRefetch(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, _ := newTestCoreClient(t, srv)

	err := validate(c, newTestSigningKey(t, 1, "unknown").sign(t, jose.RS256))
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.EqualValues(t, 1, srv.hits.Load(), "the first fetch counts toward the cooldown")
}

func TestJwksConcurrentRefetchesCollapse(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))

	srv.waitForHit(t)
	srv.setKeys(k2.publicJWK())
	release, _ := srv.holdRequests(t)
	clock.Advance(jwksRefetchCooldown)

	token := k2.sign(t, jose.RS256)
	var wg sync.WaitGroup
	errs := make([]error, 50)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = validate(c, token)
		}()
	}
	srv.waitForHit(t)
	release()
	wg.Wait()
	for _, err := range errs {
		assert.NoError(t, err)
	}
	assert.EqualValues(t, 2, srv.hits.Load(), "concurrent refetches share one request")
}

func TestJwksConcurrentFirstFetchCollapses(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	release, _ := srv.holdRequests(t)
	c, _ := newTestCoreClient(t, srv)

	token := k1.sign(t, jose.RS256)
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, validate(c, token))
		}()
	}
	srv.waitForHit(t)
	release()
	wg.Wait()
	assert.EqualValues(t, 1, srv.hits.Load())
}

func TestJwksTTL(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	require.NoError(t, validate(c, token))

	clock.Advance(jwksCacheTTL - time.Second)
	require.NoError(t, validate(c, token))
	assert.EqualValues(t, 1, srv.hits.Load(), "no fetch within the TTL")

	// The server stops listing key_1: after the TTL it is no longer trusted.
	srv.setKeys(k2.publicJWK())
	clock.Advance(time.Second)
	err := validate(c, token)
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.EqualValues(t, 2, srv.hits.Load(), "the TTL refresh replaces the set")
}

func TestJwksForcedRefetchRevokesDroppedKeys(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))

	// Emergency rotation: key_1 removed, key_2 active.
	srv.setKeys(k2.publicJWK())
	clock.Advance(jwksRefetchCooldown)
	require.NoError(t, validate(c, k2.sign(t, jose.RS256)))

	err := validate(c, k1.sign(t, jose.RS256))
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound, "a key dropped by the server is no longer trusted")
}

func TestJwksUnusableEntriesAreSkipped(t *testing.T) {
	good := newTestSigningKey(t, 0, "good")
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecJWK, err := jose.JSONWebKey{Key: &ecKey.PublicKey, KeyID: "ec", Algorithm: "ES256", Use: "sig"}.MarshalJSON()
	require.NoError(t, err)
	privJWK, err := jose.JSONWebKey{Key: good.priv, KeyID: "private", Algorithm: "RS256"}.MarshalJSON()
	require.NoError(t, err)

	encKey := newTestSigningKey(t, 1, "enc").publicJWK()
	encKey["use"] = "enc"
	rs512Key := newTestSigningKey(t, 1, "rs512").publicJWK()
	rs512Key["alg"] = "RS512"
	noKid := newTestSigningKey(t, 1, "").publicJWK()
	delete(noKid, "kid")

	srv := newJwksServer(t,
		map[string]any{"kty": "OKP", "crv": "Ed25519", "kid": "okp", "x": "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"},
		map[string]any{"kty": "unknown", "kid": "weird"},
		map[string]any{"kty": "RSA", "kid": "missing-n", "e": "AQAB"},
		json.RawMessage(ecJWK),
		json.RawMessage(privJWK),
		encKey,
		rs512Key,
		noKid,
		good.publicJWK(),
	)
	c, _ := newTestCoreClient(t, srv)

	set, err := c.GetJwks(context.Background())
	require.NoError(t, err)
	require.Len(t, set.Keys, 1)
	assert.Equal(t, "good", set.Keys[0].KeyID)
	assert.NoError(t, validate(c, good.sign(t, jose.RS256)))
}

func TestJwksNoUsableKeys(t *testing.T) {
	srv := newJwksServer(t, map[string]any{"kty": "unknown", "kid": "weird"})
	c, _ := newTestCoreClient(t, srv)

	_, err := c.GetJwks(context.Background())
	assert.ErrorIs(t, err, ErrJwksEmptyKeySet)

	srv.setKeys()
	_, err = c.GetJwks(context.Background())
	assert.ErrorIs(t, err, ErrJwksEmptyKeySet)
}

func TestJwksFirstFetchFailureIsReturned(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	srv.setStatus(http.StatusServiceUnavailable)
	c, _ := newTestCoreClient(t, srv)

	for range 2 {
		err := validate(c, k1.sign(t, jose.RS256))
		require.Error(t, err)
		var skErr *Error
		require.ErrorAs(t, err, &skErr)
		assert.Equal(t, http.StatusServiceUnavailable, skErr.StatusCode)
	}
	assert.EqualValues(t, 2, srv.hits.Load(), "with nothing cached every call retries, as before")

	srv.setStatus(http.StatusOK)
	assert.NoError(t, validate(c, k1.sign(t, jose.RS256)))
}

func TestJwksRefreshFailureServesStaleSet(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	require.NoError(t, validate(c, token))

	srv.setStatus(http.StatusInternalServerError)
	clock.Advance(jwksCacheTTL)
	assert.NoError(t, validate(c, token), "stale keys keep validating when the refresh fails")
	assert.EqualValues(t, 2, srv.hits.Load())

	set, err := c.GetJwks(context.Background())
	require.NoError(t, err)
	assert.Len(t, set.Keys, 1)
	assert.EqualValues(t, 2, srv.hits.Load(), "no retry within the cooldown")

	clock.Advance(jwksRefetchCooldown)
	assert.NoError(t, validate(c, token))
	assert.EqualValues(t, 3, srv.hits.Load(), "retried after the cooldown")

	srv.setStatus(http.StatusOK)
	k2 := newTestSigningKey(t, 1, "key_2")
	srv.setKeys(k2.publicJWK())
	clock.Advance(jwksRefetchCooldown)
	require.NoError(t, validate(c, k2.sign(t, jose.RS256)))
	assert.ErrorIs(t, validate(c, token), jose.ErrJWKSKidNotFound, "a successful refresh replaces the stale set")
}

func TestJwksForcedRefetchFailure(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))

	srv.setStatus(http.StatusBadGateway)
	clock.Advance(jwksRefetchCooldown)
	err := validate(c, newTestSigningKey(t, 1, "key_2").sign(t, jose.RS256))
	require.Error(t, err)
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	var skErr *Error
	require.ErrorAs(t, err, &skErr)
	assert.Equal(t, http.StatusBadGateway, skErr.StatusCode)

	assert.NoError(t, validate(c, k1.sign(t, jose.RS256)), "known keys keep validating")
}

func TestJwksTokenWithoutKidDoesNotRefetch(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))

	clock.Advance(jwksRefetchCooldown)
	err := validate(c, newTestSigningKey(t, 0, "").sign(t, jose.RS256))
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.EqualValues(t, 1, srv.hits.Load())
}

func TestJwksOnlyRS256Accepted(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, _ := newTestCoreClient(t, srv)

	for _, alg := range []jose.SignatureAlgorithm{jose.RS512, jose.PS256} {
		err := validate(c, k1.sign(t, alg))
		assert.Error(t, err, string(alg))
	}

	hmacSigner, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.HS256, Key: []byte("0123456789abcdef0123456789abcdef")},
		(&jose.SignerOptions{}).WithHeader("kid", "key_1"))
	require.NoError(t, err)
	jws, err := hmacSigner.Sign([]byte(`{"exp":9999999999}`))
	require.NoError(t, err)
	token, err := jws.CompactSerialize()
	require.NoError(t, err)
	assert.Error(t, validate(c, token))
}

func TestGetJwksReturnsCopy(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, _ := newTestCoreClient(t, srv)

	set, err := c.GetJwks(context.Background())
	require.NoError(t, err)
	set.Keys[0].KeyID = "tampered"
	set.Keys = nil

	assert.NoError(t, validate(c, k1.sign(t, jose.RS256)))
}

func TestJwksMalformedDocument(t *testing.T) {
	srv := newJwksServer(t)
	srv.setRawBody("not json")
	c, _ := newTestCoreClient(t, srv)

	_, err := c.GetJwks(context.Background())
	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrJwksEmptyKeySet))
}

func TestPackageValidateTokenDoesNotRefetch(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	var calls atomic.Int32
	jwksFn := func(context.Context) (*jose.JSONWebKeySet, error) {
		calls.Add(1)
		return &jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &k1.priv.PublicKey, KeyID: k1.kid}}}, nil
	}

	_, err := ValidateToken[Claims](context.Background(), k2.sign(t, jose.RS256), jwksFn)
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.EqualValues(t, 1, calls.Load())

	claims, err := ValidateToken[Claims](context.Background(), k1.sign(t, jose.RS256), jwksFn)
	require.NoError(t, err)
	assert.Equal(t, "user_1", (*claims)["sub"])
}

func TestJwksStaleCallersDoNotWaitForScheduledRefresh(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	require.NoError(t, validate(c, token))
	srv.waitForHit(t)

	release, released := srv.holdRequests(t)
	clock.Advance(jwksCacheTTL)

	starter := make(chan error, 1)
	go func() { starter <- validate(c, token) }()
	srv.waitForHit(t)

	// The refresh is held open: every other caller must return without it.
	const others = 19
	var wg sync.WaitGroup
	errs := make([]error, others)
	for i := range others {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = validate(c, token)
		}()
	}
	allDone := make(chan struct{})
	go func() { wg.Wait(); close(allDone) }()
	await(t, allDone, "callers holding a stale set")
	assert.False(t, released(), "the other callers returned while the refresh was still in flight")
	for _, err := range errs {
		assert.NoError(t, err)
	}

	release()
	assert.NoError(t, await(t, starter, "the caller that started the refresh"))
	assert.EqualValues(t, 2, srv.hits.Load(), "one scheduled refresh for all concurrent callers")
}

func TestJwksScheduledRefreshStarterHonoursContext(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	require.NoError(t, validate(c, token))
	srv.waitForHit(t)

	srv.setKeys(k2.publicJWK())
	release, released := srv.holdRequests(t)
	clock.Advance(jwksCacheTTL)

	ctx, cancel := context.WithCancel(context.Background())
	starter := make(chan error, 1)
	go func() { starter <- validateCtx(ctx, c, token) }()
	srv.waitForHit(t)
	cancel()
	assert.NoError(t, await(t, starter, "the cancelled starter"), "a starter whose context ends uses the cached set")
	assert.False(t, released())

	release()
	// The shared fetch still completes and replaces the set.
	require.Eventually(t, func() bool {
		snap := c.jwks.Load()
		return snap != nil && len(snap.set.Key("key_2")) == 1
	}, 5*time.Second, time.Millisecond)
	assert.ErrorIs(t, validate(c, token), jose.ErrJWKSKidNotFound)
	assert.NoError(t, validate(c, k2.sign(t, jose.RS256)))
	assert.EqualValues(t, 2, srv.hits.Load())
}

func TestJwksForcedRefetchHonoursCallerContext(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))
	srv.waitForHit(t)

	srv.setKeys(k1.publicJWK(), k2.publicJWK())
	release, released := srv.holdRequests(t)
	clock.Advance(jwksRefetchCooldown)
	token := k2.sign(t, jose.RS256)

	patient := make(chan error, 1)
	go func() { patient <- validate(c, token) }()
	srv.waitForHit(t)

	ctx, cancel := context.WithCancel(context.Background())
	impatient := make(chan error, 1)
	go func() { impatient <- validateCtx(ctx, c, token) }()
	cancel()
	err := await(t, impatient, "the cancelled caller")
	assert.False(t, released(), "the cancelled caller returned while the fetch was still in flight")
	assert.ErrorIs(t, err, context.Canceled)
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)

	release()
	assert.NoError(t, await(t, patient, "the patient caller"), "the shared fetch completes for the other callers")
	assert.EqualValues(t, 2, srv.hits.Load())
	assert.NoError(t, validate(c, token))
}

func TestJwksFlightSkipsFetchWhenSetAlreadyReplaced(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))
	first := c.jwks.Load()

	clock.Advance(jwksRefetchCooldown)
	_ = validate(c, newTestSigningKey(t, 1, "unknown").sign(t, jose.RS256))
	second := c.jwks.Load()
	require.NotSame(t, first, second)
	require.EqualValues(t, 2, srv.hits.Load())

	// A caller that saw the first set reaches the shared fetch after the set
	// was replaced and the cooldown has passed: it gets the replacement and
	// makes no request.
	clock.Advance(jwksRefetchCooldown)
	got, err := c.fetchJwksShared(context.Background(), first, true)
	require.NoError(t, err)
	assert.Same(t, second, got)
	assert.EqualValues(t, 2, srv.hits.Load())
}

func TestJwksScheduledRefreshAndForcedRefetchShareOneRequest(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	k2 := newTestSigningKey(t, 1, "key_2")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	require.NoError(t, validate(c, k1.sign(t, jose.RS256)))
	srv.waitForHit(t)

	srv.setKeys(k1.publicJWK(), k2.publicJWK())
	release, _ := srv.holdRequests(t)
	clock.Advance(jwksCacheTTL)

	scheduled := make(chan error, 1)
	go func() { scheduled <- validate(c, k1.sign(t, jose.RS256)) }()
	srv.waitForHit(t)

	forced := make(chan error, 1)
	go func() { forced <- validate(c, k2.sign(t, jose.RS256)) }()
	// The new key can only be known once the held fetch completes, so a
	// forced caller that returns now did not join it. Giving it a moment to
	// reach the shared fetch only adds coverage; it cannot cause a failure.
	select {
	case err := <-forced:
		t.Fatalf("forced refetch returned before the shared fetch completed: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	release()
	assert.NoError(t, await(t, forced, "the forced refetch"), "the forced refetch joins the scheduled refresh")
	assert.NoError(t, await(t, scheduled, "the scheduled refresh"))
	assert.EqualValues(t, 2, srv.hits.Load())
}

func TestJwksNoUsableKeysKeepsCachedSet(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	srv := newJwksServer(t, k1.publicJWK())
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	require.NoError(t, validate(c, token))

	srv.setKeys(map[string]any{"kty": "unknown", "kid": "weird"})
	clock.Advance(jwksRefetchCooldown)
	err := validate(c, newTestSigningKey(t, 1, "key_2").sign(t, jose.RS256))
	assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
	assert.ErrorIs(t, err, ErrJwksEmptyKeySet)
	assert.EqualValues(t, 2, srv.hits.Load())
	assert.NoError(t, validate(c, token), "a forced refetch with no usable key keeps the cached set")

	clock.Advance(jwksCacheTTL)
	assert.NoError(t, validate(c, token), "a scheduled refresh with no usable key keeps the cached set")
	assert.EqualValues(t, 3, srv.hits.Load())
}

func TestClientValidationMethodsRefetchRotatedKeys(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, s *scalekitClient, srv *jwksServer, token string) error
	}{
		{"AuthenticateWithCode", func(ctx context.Context, s *scalekitClient, srv *jwksServer, token string) error {
			srv.setIDToken(token)
			_, err := s.AuthenticateWithCode(ctx, "code", "https://app.example.com/callback", AuthenticationOptions{})
			return err
		}},
		{"GetIdpInitiatedLoginClaims", func(ctx context.Context, s *scalekitClient, _ *jwksServer, token string) error {
			_, err := s.GetIdpInitiatedLoginClaims(ctx, token)
			return err
		}},
		{"GetAccessTokenClaims", func(ctx context.Context, s *scalekitClient, _ *jwksServer, token string) error {
			_, err := s.GetAccessTokenClaims(ctx, token)
			return err
		}},
		{"ValidateAccessToken", func(ctx context.Context, s *scalekitClient, _ *jwksServer, token string) error {
			ok, err := s.ValidateAccessToken(ctx, token)
			if err == nil && !ok {
				return errors.New("ValidateAccessToken returned false without an error")
			}
			return err
		}},
		{"ValidateTokenWithOptions", func(ctx context.Context, s *scalekitClient, _ *jwksServer, token string) error {
			ok, err := s.ValidateTokenWithOptions(ctx, token, nil)
			if err == nil && !ok {
				return errors.New("ValidateTokenWithOptions returned false without an error")
			}
			return err
		}},
		{"ValidateToken", func(ctx context.Context, s *scalekitClient, _ *jwksServer, token string) error {
			_, err := s.ValidateToken(ctx, token)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			k1 := newTestSigningKey(t, 0, "key_1")
			k2 := newTestSigningKey(t, 1, "key_2")
			srv := newJwksServer(t, k1.publicJWK())
			core, clock := newTestCoreClient(t, srv)
			client := newScalekitClient(core)

			require.NoError(t, tt.call(ctx, client, srv, k1.sign(t, jose.RS256)))

			srv.setKeys(k2.publicJWK())
			clock.Advance(jwksRefetchCooldown)
			assert.NoError(t, tt.call(ctx, client, srv, k2.sign(t, jose.RS256)), "rotated key validates")
			assert.EqualValues(t, 2, srv.hits.Load())

			clock.Advance(jwksRefetchCooldown)
			err := tt.call(ctx, client, srv, newTestSigningKey(t, 2, "unknown").sign(t, jose.RS256))
			assert.ErrorIs(t, err, jose.ErrJWKSKidNotFound)
			assert.ErrorIs(t, tt.call(ctx, client, srv, k1.sign(t, jose.RS256)), jose.ErrJWKSKidNotFound, "dropped key is revoked")
		})
	}
}

func TestJwksResponseBodyIsCapped(t *testing.T) {
	k1 := newTestSigningKey(t, 0, "key_1")
	keyJSON, err := json.Marshal(k1.publicJWK())
	require.NoError(t, err)
	// Valid JSON that is only too large: without the cap it would parse.
	oversized := `{"keys":[` + string(keyJSON) + `]` + strings.Repeat(" ", maxJwksBodyBytes) + `}`

	srv := newJwksServer(t, k1.publicJWK())
	srv.setRawBody(oversized)
	c, clock := newTestCoreClient(t, srv)
	token := k1.sign(t, jose.RS256)
	assert.Error(t, validate(c, token), "an oversized first response is an error")

	srv.setRawBody("")
	require.NoError(t, validate(c, token))
	srv.setRawBody(oversized)
	clock.Advance(jwksCacheTTL)
	assert.NoError(t, validate(c, token), "an oversized refresh keeps the cached set")
	assert.EqualValues(t, 3, srv.hits.Load())
}
