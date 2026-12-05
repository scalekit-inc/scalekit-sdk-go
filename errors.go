package scalekit

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Sentinel errors returned by SDK methods. Use errors.Is to check for specific conditions.
var (
	// ErrRefreshTokenRequired is returned when RefreshAccessToken is called with an empty refresh token.
	ErrRefreshTokenRequired = errors.New("refresh token is required")

	// ErrClientSecretRequired is returned when client_credentials auth is attempted
	// without a configured client secret.
	ErrClientSecretRequired = errors.New("client secret is required for authentication")

	// ErrClientIdRequired is returned when client_credentials auth is attempted
	// without a client id.
	ErrClientIdRequired = errors.New("client id is required for authentication")

	// ErrTokenRequired is returned when a token argument is required but was empty.
	ErrTokenRequired = errors.New("token is required")

	// ErrTokenExpired is returned when a JWT's exp claim is in the past.
	ErrTokenExpired = errors.New("token has expired")

	// ErrMissingExpClaim is returned when a JWT has no exp claim.
	ErrMissingExpClaim = errors.New("token missing required exp claim")

	// ErrAuthRequestIdRequired is returned when ResendPasswordlessEmail is called without an authRequestId.
	ErrAuthRequestIdRequired = errors.New("authRequestId is required")

	// ErrTokenValidationFailed is returned when opaque-token validation fails due to the token
	// being invalid, revoked, expired, or not found (joined with the original Connect error
	// via errors.Join; use errors.Is or errors.As to inspect the underlying cause).
	ErrTokenValidationFailed = errors.New("token validation failed")

	// ErrCodeOrLinkTokenRequired is returned when VerifyPasswordlessEmail is called without
	// a Code or LinkToken in the options.
	ErrCodeOrLinkTokenRequired = errors.New("code or link token is required")

	// ErrOrganizationIdRequired is returned when an organizationId argument is required but was empty.
	ErrOrganizationIdRequired = errors.New("organizationId is required")

	// ErrQueryRequired is returned when a search method is called with an
	// empty query.
	ErrQueryRequired = errors.New("query is required")

	// ErrSecretIdRequired is returned when a secretId argument is required but was empty.
	ErrSecretIdRequired = errors.New("secretId is required")

	// ErrResourceIdRequired is returned when a resourceId argument is required but was empty.
	ErrResourceIdRequired = errors.New("resourceId is required")

	// ErrConsentIdRequired is returned when a consentId argument is required but was empty.
	ErrConsentIdRequired = errors.New("consentId is required")

	// ErrRoleNameRequired is returned when a roleName argument is required but was empty.
	ErrRoleNameRequired = errors.New("roleName is required")

	// ErrDefaultCreatorRoleRequired is returned when UpdateDefaultRoles is called without a defaultCreatorRole.
	ErrDefaultCreatorRoleRequired = errors.New("defaultCreatorRole is required")

	// ErrDefaultMemberRoleRequired is returned when UpdateDefaultRoles is called without a defaultMemberRole.
	ErrDefaultMemberRoleRequired = errors.New("defaultMemberRole is required")

	// ErrDirectoryNotFound is returned when no directory exists for the given organization.
	ErrDirectoryNotFound = errors.New("directory does not exist for organization")

	// Deprecated: ErrInvalidExpClaimFormat is now an alias for ErrMissingExpClaim; they are
	// the same error value so existing errors.Is checks continue to work unchanged.
	// Note: the previous error fired when exp was present but had an unexpected type; that
	// path is eliminated — exp parse errors now surface as json.Unmarshal errors.
	// Use ErrMissingExpClaim to check for an absent exp claim.
	ErrInvalidExpClaimFormat = ErrMissingExpClaim

	// ErrCodeRequired is returned when AuthenticateWithCode is called with an empty code.
	ErrCodeRequired = errors.New("code is required")

	// ErrRedirectUriRequired is returned when AuthenticateWithCode is called with an empty redirectUri.
	ErrRedirectUriRequired = errors.New("redirectUri is required")

	// ErrAuthenticationResponseMissingIdToken is returned when the auth response has no id_token.
	ErrAuthenticationResponseMissingIdToken = errors.New("authentication response missing id_token")

	// ErrMissingRequiredHeaders is returned when webhook verification is missing required headers.
	ErrMissingRequiredHeaders = errors.New("missing required headers")

	// ErrInvalidSecret is returned when the webhook secret format is invalid.
	ErrInvalidSecret = errors.New("invalid secret")

	// ErrInvalidSignature is returned when the webhook signature does not match.
	ErrInvalidSignature = errors.New("invalid signature")

	// ErrMessageTimestampTooOld is returned when the webhook message timestamp is too far in the past.
	ErrMessageTimestampTooOld = errors.New("message timestamp too old")

	// ErrMessageTimestampTooNew is returned when the webhook message timestamp is too far in the future.
	ErrMessageTimestampTooNew = errors.New("message timestamp too new")

	// ErrJwksFunctionRequired is returned when ValidateToken is called with a nil jwks function.
	ErrJwksFunctionRequired = errors.New("jwks function is required")

	// ErrAuthenticationResponseMissingAccessToken is returned when the authentication response has no access_token.
	ErrAuthenticationResponseMissingAccessToken = errors.New("authentication response missing access_token")

	// ErrJwksEmptyKeySet is returned when the JWKS endpoint returns a key set with no keys.
	ErrJwksEmptyKeySet = errors.New("JWKS endpoint returned empty key set")

	// ErrIssuerMismatch is returned when a token's iss claim does not match the
	// expected issuer supplied via ValidateTokenOptions.Issuer. The error wraps
	// this sentinel, so callers can match it with errors.Is while the message
	// still carries the actual and expected issuer values.
	ErrIssuerMismatch = errors.New("token issuer mismatch")

	// ErrInvalidPageSize is returned when a requested page size is negative or
	// exceeds the uint32 range accepted by the API.
	ErrInvalidPageSize = errors.New("page size is out of range")

	// ErrClientNotInResource is returned by DeleteResourceClient when the given
	// clientId does not belong to the given resourceId. The error wraps this
	// sentinel, so callers can match it with errors.Is while the message still
	// carries the actual client and resource ids.
	ErrClientNotInResource = errors.New("client does not belong to resource")

	// ErrAudienceNotSettable is returned by CreateResourceClient when the
	// caller supplies a non-empty Audience, and by UpdateResourceClient when
	// the caller includes "audience" in the update mask. Audience cannot be
	// set through this SDK at all, on create or update, for any resource
	// type — it is always server-determined — so both are rejected outright
	// rather than silently accepted and ignored.
	ErrAudienceNotSettable = errors.New("audience cannot be set via the SDK; it is always server-determined")
)

// errorCore holds the common fields for SDK errors. Unexported so HTTPError can embed it without
// the embedded field name shadowing the Error() method (embedding "Error" would shadow).
type errorCore struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *errorCore) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *errorCore) Unwrap() error {
	return e.Err
}

// Error represents an error returned by the SDK. Currently it only covers non-2xx HTTP responses.
// Use errors.As(err, &e) to extract: var e *scalekit.Error; if errors.As(err, &e) { code := e.StatusCode }.
type Error struct {
	errorCore
}

// httpErrorFromResponse reads the response body (capped at maxErrorBodyBytes to avoid
// unbounded memory use on server-controlled error payloads) and returns an HTTPError for
// non-success responses. The prefix is used in the error message (e.g. "authentication failed").
// The caller is responsible for closing resp.Body; this function may consume part or all of it.
func httpErrorFromResponse(resp *http.Response, prefix string) *Error {
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes+1))
	if readErr != nil {
		return &Error{errorCore: errorCore{StatusCode: resp.StatusCode, Message: readErr.Error(), Err: readErr}}
	}
	msg := strings.TrimSpace(string(body))
	if len(body) > maxErrorBodyBytes {
		msg = strings.TrimSpace(string(body[:maxErrorBodyBytes])) + " …(truncated)"
	}
	err := fmt.Errorf("%s: HTTP %d: %s", prefix, resp.StatusCode, msg)
	return &Error{errorCore: errorCore{StatusCode: resp.StatusCode, Message: err.Error(), Err: err}}
}
