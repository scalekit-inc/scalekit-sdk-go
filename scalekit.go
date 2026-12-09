package scalekit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
)

const authorizeEndpoint = "oauth/authorize"
const logoutEndpoint = "oidc/logout"

const (
	GrantTypeAuthorizationCode GrantType = "authorization_code"
	GrantTypeRefreshToken      GrantType = "refresh_token"
	GrantTypeClientCredentials GrantType = "client_credentials"
)

var (
	webhookTolerance        = 5 * time.Minute
	webhookSignatureVersion = "v1"
)

type GrantType = string

type Scalekit interface {
	Connection() Connection
	Directory() Directory
	Domain() Domain
	Organization() Organization
	User() UserService
	Passwordless() PasswordlessService
	Auth() AuthService
	Client() ClientService
	Session() SessionService
	Role() RoleService
	Permission() PermissionService
	WebAuthn() WebAuthnService
	Token() TokenService
	Events() EventsService
	M2M() M2MService
	Resources() ResourceService
	GetAuthorizationUrl(redirectUri string, options AuthorizationUrlOptions) (*url.URL, error)
	// AuthenticateWithCode exchanges an authorization code for tokens and
	// validates the returned ID token, whose claims are returned in User.
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	AuthenticateWithCode(ctx context.Context, code string, redirectUri string, options AuthenticationOptions) (*AuthenticationResponse, error)
	// GetIdpInitiatedLoginClaims validates an IdP-initiated login token and
	// returns its claims.
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	GetIdpInitiatedLoginClaims(ctx context.Context, idpInitiateLoginToken string) (*IdpInitiatedLoginClaims, error)
	// ValidateAccessToken reports whether accessToken has a valid signature and
	// has not expired; on failure it returns false and the reason.
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	ValidateAccessToken(ctx context.Context, accessToken string) (bool, error)
	// ValidateTokenWithOptions validates a signed JWT (access token or ID token)
	// and the optional checks in options (audience, issuer, scopes).
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	ValidateTokenWithOptions(ctx context.Context, token string, options *ValidateTokenOptions) (bool, error)
	VerifyWebhookPayload(secret string, headers map[string]string, payload []byte) (bool, error)
	VerifyInterceptorPayload(secret string, headers map[string]string, payload []byte) (bool, error)
	RefreshAccessToken(ctx context.Context, refreshToken string) (*TokenResponse, error)
	GetLogoutUrl(options LogoutUrlOptions) (*url.URL, error)
	GenerateClientToken(ctx context.Context, options GenerateClientTokenOptions) (*ClientTokenResponse, error)
	GetClientAccessToken(ctx context.Context) (string, error)
	// ValidateToken validates the token signature and expiry, then returns all
	// claims as a Claims map (map[string]interface{}). For strongly-typed claim
	// structs use the package-level generic ValidateToken[T] function directly;
	// it uses the key function you pass and does not fetch keys again when they
	// rotate.
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	ValidateToken(ctx context.Context, token string) (Claims, error)
	// GetAccessTokenClaims validates accessToken and returns its claims.
	//
	// Signing keys are cached for 10 minutes and fetched again when a token names
	// a key ID the cache does not hold (at most once every 30 seconds), so tokens
	// signed with a rotated key validate without a restart. A token whose key ID
	// is still unknown fails with an error matching jose.ErrJWKSKidNotFound.
	GetAccessTokenClaims(ctx context.Context, accessToken string) (*AccessTokenClaims, error)
	GeneratePKCEConfiguration(options PKCEOptions) (*PKCEConfiguration, error)
	WithSecret(clientSecret string) Scalekit
}

type scalekitClient struct {
	coreClient   *coreClient
	connection   Connection
	domain       Domain
	organization Organization
	directory    Directory
	user         UserService
	passwordless PasswordlessService
	auth         AuthService
	oidcClient   ClientService
	session      SessionService
	role         RoleService
	permission   PermissionService
	webauthn     WebAuthnService
	token        TokenService
	events       EventsService
	m2m          M2MService
	resources    ResourceService
}

type AuthorizationUrlOptions struct {
	ConnectionId        string
	OrganizationId      string
	Scopes              []string
	State               string
	Nonce               string
	DomainHint          string
	LoginHint           string
	CodeChallenge       string
	CodeChallengeMethod string
	Provider            string
	Prompt              string
}

type AuthenticationOptions struct {
	CodeVerifier string
}

// ValidateTokenOptions defines optional validations for token verification.
type ValidateTokenOptions struct {
	// Audience is the optional set of accepted aud claim values. Validation
	// succeeds when any configured audience matches.
	Audience []string

	// Scopes is the optional set of scopes that must be present in the token's
	// space-delimited scope claim.
	Scopes []string

	// Issuer is the optional expected issuer. When non-empty, validation fails
	// unless it matches the token's iss claim.
	Issuer string

	// Issuers is the optional set of accepted issuers. Validation succeeds when
	// the token's iss claim exactly equals any entry (no trailing-slash
	// normalization). It combines with Issuer: the accepted set is Issuer (when
	// non-empty) plus every entry of Issuers.
	//
	// The issuer check is skipped only when Issuer is empty and Issuers is empty
	// or nil. A non-empty Issuers is always enforced, even if its entries are
	// blank, so configuration built from unset values fails closed instead of
	// silently skipping validation. A token with no iss claim never matches.
	Issuers []string
}

type AuthenticationResponse struct {
	User         User
	IdToken      string
	AccessToken  string
	ExpiresIn    int
	RefreshToken string
}

type (
	Claims  map[string]interface{}
	idAlias IdTokenClaims
	atAlias AccessTokenClaims
	tkAlias TokenClaims
)

type IdTokenClaims struct {
	Id                  string     `json:"sub"`
	Username            string     `json:"preferred_username"`
	Name                string     `json:"name"`
	GivenName           string     `json:"given_name"`
	FamilyName          string     `json:"family_name"`
	Email               string     `json:"email"`
	EmailVerified       bool       `json:"email_verified"`
	PhoneNumber         string     `json:"phone_number"`
	PhoneNumberVerified bool       `json:"phone_number_verified"`
	Profile             string     `json:"profile"`
	Picture             string     `json:"picture"`
	Gender              string     `json:"gender"`
	BirthDate           string     `json:"birthdate"`
	ZoneInfo            string     `json:"zoneinfo"`
	Locale              string     `json:"locale"`
	UpdatedAt           string     `json:"updated_at"`
	Identities          []Identity `json:"identities"`
	Metadata            string     `json:"metadata"`
	Claims              Claims     `json:"-"`
}

func (i *IdTokenClaims) UnmarshalJSON(data []byte) error {
	return unmarshalJson(data, (*idAlias)(i), &i.Claims)
}

type Audience []string

type AccessTokenClaims struct {
	Sub      string   `json:"sub"`
	Iss      string   `json:"iss"`
	Audience Audience `json:"aud,omitempty"`
	Iat      int      `json:"iat"`
	Exp      int      `json:"exp"`
	Claims   Claims   `json:"-"`
}

func (a *AccessTokenClaims) UnmarshalJSON(data []byte) error {
	return unmarshalJson(data, (*atAlias)(a), &a.Claims)
}

type TokenClaims struct {
	Sub      string   `json:"sub"`
	Iss      string   `json:"iss"`
	Audience Audience `json:"aud,omitempty"`
	Iat      int      `json:"iat"`
	Exp      int      `json:"exp"`
	Claims   Claims   `json:"-"`
}

func (t *TokenClaims) UnmarshalJSON(data []byte) error {
	return unmarshalJson(data, (*tkAlias)(t), &t.Claims)
}

type User = IdTokenClaims

type Identity struct {
	ConnectionId          string `json:"connection_id"`
	OrganizationId        string `json:"organization_id"`
	ConnectionType        string `json:"connection_type"`
	ProviderName          string `json:"provider_name"`
	Social                bool   `json:"social"`
	ProviderRawAttributes string `json:"provider_raw_attributes"`
}

type IdpInitiatedLoginClaims struct {
	ConnectionID   string  `json:"connection_id"`
	OrganizationID string  `json:"organization_id"`
	LoginHint      string  `json:"login_hint"`
	RelayState     *string `json:"relay_state"`
}

type TokenResponse struct {
	AccessToken  string
	IdToken      string
	RefreshToken string
	ExpiresIn    int
}

// GenerateClientTokenOptions defines inputs for client-credentials token generation.
type GenerateClientTokenOptions struct {
	// ClientID is the OAuth client identifier used for the token request.
	// Required.
	ClientID string

	// ClientSecret is the OAuth client secret paired with ClientID.
	// Required.
	ClientSecret string

	// Scopes is the optional set of scopes to request. When provided, the SDK
	// sends them as a single space-delimited "scope" parameter.
	// Optional.
	Scopes []string
}

type ClientTokenResponse struct {
	AccessToken string
	ExpiresIn   int
}

type LogoutUrlOptions struct {
	IdTokenHint           string
	PostLogoutRedirectUri string
	State                 string
}

// NewScalekitClient creates a new Scalekit client.
//
// For backward compatibility, when a value is provided in opts and opts[0] is a
// string, it is treated as client_secret.
func NewScalekitClient(envUrl, clientId string, opts ...any) Scalekit {
	clientSecret := ""
	if len(opts) > 0 {
		if secret, ok := opts[0].(string); ok {
			clientSecret = secret
		}
	}
	return newScalekitClient(newCoreClient(envUrl, clientId, clientSecret))
}

func newScalekitClient(coreClient *coreClient) *scalekitClient {
	return &scalekitClient{
		coreClient:   coreClient,
		connection:   newConnectionClient(coreClient),
		directory:    newDirectoryClient(coreClient),
		domain:       newDomainClient(coreClient),
		organization: newOrganizationClient(coreClient),
		user:         newUserClient(coreClient),
		passwordless: newPasswordlessClient(coreClient),
		auth:         newAuthService(coreClient),
		oidcClient:   newClientService(coreClient),
		session:      newSessionClient(coreClient),
		role:         newRoleService(coreClient),
		permission:   newPermissionService(coreClient),
		webauthn:     newWebAuthnClient(coreClient),
		token:        newTokenService(coreClient),
		events:       newEventsService(coreClient),
		m2m:          newM2MService(coreClient),
		resources:    newResourceService(coreClient),
	}
}

func (s *scalekitClient) WithSecret(clientSecret string) Scalekit {
	core := newCoreClient(s.coreClient.envUrl, s.coreClient.clientId, clientSecret)
	core.sdkVersion = s.coreClient.sdkVersion
	core.apiVersion = s.coreClient.apiVersion
	core.userAgent = s.coreClient.userAgent
	return newScalekitClient(core)
}

func (s *scalekitClient) Connection() Connection {
	return s.connection
}

func (s *scalekitClient) Directory() Directory {
	return s.directory
}

func (s *scalekitClient) Domain() Domain {
	return s.domain
}

func (s *scalekitClient) Organization() Organization {
	return s.organization
}

func (s *scalekitClient) User() UserService {
	return s.user
}

func (s *scalekitClient) Passwordless() PasswordlessService {
	return s.passwordless
}

func (s *scalekitClient) Auth() AuthService {
	return s.auth
}

func (s *scalekitClient) Client() ClientService {
	return s.oidcClient
}

func (s *scalekitClient) Session() SessionService {
	return s.session
}

func (s *scalekitClient) Role() RoleService {
	return s.role
}

func (s *scalekitClient) Permission() PermissionService {
	return s.permission
}

func (s *scalekitClient) WebAuthn() WebAuthnService {
	return s.webauthn
}

func (s *scalekitClient) Token() TokenService {
	return s.token
}

func (s *scalekitClient) Events() EventsService {
	return s.events
}

func (s *scalekitClient) M2M() M2MService {
	return s.m2m
}

func (s *scalekitClient) Resources() ResourceService {
	return s.resources
}

func (s *scalekitClient) GetAuthorizationUrl(redirectUri string, options AuthorizationUrlOptions) (*url.URL, error) {
	scopes := []string{"openid", "profile", "email"}
	if options.Scopes != nil {
		scopes = options.Scopes[:]
	}
	qs := url.Values{}
	qs.Set("response_type", "code")
	qs.Set("client_id", s.coreClient.clientId)
	qs.Set("redirect_uri", redirectUri)
	qs.Set("scope", strings.Join(scopes, " "))
	if options.State != "" {
		qs.Set("state", options.State)
	}
	if options.Nonce != "" {
		qs.Set("nonce", options.Nonce)
	}
	if options.LoginHint != "" {
		qs.Set("login_hint", options.LoginHint)
	}
	if options.DomainHint != "" {
		qs.Set("domain_hint", options.DomainHint)
		qs.Set("domain", options.DomainHint)
	}
	if options.ConnectionId != "" {
		qs.Set("connection_id", options.ConnectionId)
	}
	if options.OrganizationId != "" {
		qs.Set("organization_id", options.OrganizationId)
	}
	if options.CodeChallenge != "" {
		qs.Set("code_challenge", options.CodeChallenge)
	}
	if options.CodeChallengeMethod != "" {
		qs.Set("code_challenge_method", options.CodeChallengeMethod)
	}
	if options.Provider != "" {
		qs.Set("provider", options.Provider)
	}
	if options.Prompt != "" {
		qs.Set("prompt", options.Prompt)
	}

	parsedUrl, err := url.Parse(fmt.Sprintf("%s/%s", s.coreClient.envUrl, authorizeEndpoint))
	if err != nil {
		return nil, err
	}
	parsedUrl.RawQuery = qs.Encode()

	return parsedUrl, nil
}

func (s *scalekitClient) AuthenticateWithCode(
	ctx context.Context,
	code string,
	redirectUri string,
	options AuthenticationOptions,
) (*AuthenticationResponse, error) {
	if code == "" {
		return nil, ErrCodeRequired
	}
	if redirectUri == "" {
		return nil, ErrRedirectUriRequired
	}
	qs := url.Values{}
	qs.Add("code", code)
	qs.Add("redirect_uri", redirectUri)
	qs.Add("grant_type", GrantTypeAuthorizationCode)
	qs.Add("client_id", s.coreClient.clientId)
	if s.coreClient.clientSecret != "" {
		qs.Add("client_secret", s.coreClient.clientSecret)
	}
	if options.CodeVerifier != "" {
		qs.Add("code_verifier", options.CodeVerifier)
	}
	authResp, err := s.coreClient.authenticate(ctx, qs)
	if err != nil {
		return nil, err
	}
	if authResp.IdToken == "" {
		return nil, ErrAuthenticationResponseMissingIdToken
	}
	claims, err := validateTokenWithRefresh[IdTokenClaims](ctx, authResp.IdToken, s.coreClient)
	if err != nil {
		return nil, err
	}

	return &AuthenticationResponse{
		User:         *claims,
		IdToken:      authResp.IdToken,
		AccessToken:  authResp.AccessToken,
		ExpiresIn:    authResp.ExpiresIn,
		RefreshToken: authResp.RefreshToken,
	}, nil
}

func (s *scalekitClient) GetIdpInitiatedLoginClaims(ctx context.Context, idpInitiateLoginToken string) (*IdpInitiatedLoginClaims, error) {
	return validateTokenWithRefresh[IdpInitiatedLoginClaims](ctx, idpInitiateLoginToken, s.coreClient)
}

func (s *scalekitClient) GetAccessTokenClaims(ctx context.Context, accessToken string) (*AccessTokenClaims, error) {
	return validateTokenWithRefresh[AccessTokenClaims](ctx, accessToken, s.coreClient)
}

func (s *scalekitClient) ValidateAccessToken(ctx context.Context, accessToken string) (bool, error) {
	_, err := validateTokenWithRefresh[AccessTokenClaims](ctx, accessToken, s.coreClient)
	if err != nil {
		return false, err
	}
	return true, nil
}

// ValidateTokenWithOptions validates a signed JWT (access token or ID token)
// and enforces optional checks such as audience and scope validation.
func (s *scalekitClient) ValidateTokenWithOptions(ctx context.Context, token string, options *ValidateTokenOptions) (bool, error) {
	claims, err := validateTokenWithRefresh[TokenClaims](ctx, token, s.coreClient)
	if err != nil {
		return false, err
	}
	if options == nil {
		return true, nil
	}

	if len(options.Audience) > 0 {
		audienceSet := map[string]struct{}{}
		for _, audience := range claims.Audience {
			audienceSet[audience] = struct{}{}
		}

		matched := false
		for _, audience := range options.Audience {
			if _, ok := audienceSet[audience]; ok {
				matched = true
				break
			}
		}
		if !matched {
			return false, fmt.Errorf("none of the expected audiences found in token aud claim")
		}
	}

	if err := validateIssuer(claims.Iss, options); err != nil {
		return false, err
	}

	if len(options.Scopes) == 0 {
		return true, nil
	}

	scopeClaim, ok := claims.Claims["scope"]
	if !ok {
		return false, fmt.Errorf("token missing scope claim")
	}
	scopeValue, ok := scopeClaim.(string)
	if !ok {
		return false, fmt.Errorf("token scope claim must be a string")
	}

	scopeSet := map[string]struct{}{}
	for _, scope := range strings.Fields(scopeValue) {
		scopeSet[scope] = struct{}{}
	}

	for _, scope := range options.Scopes {
		if _, ok := scopeSet[scope]; !ok {
			return false, fmt.Errorf("missing expected scope %q in token scope claim", scope)
		}
	}

	return true, nil
}

func (s *scalekitClient) VerifyWebhookPayload(
	secret string,
	headers map[string]string,
	payload []byte,
) (bool, error) {
	return s.VerifyPayloadSignature(secret, headers, payload)
}

func (s *scalekitClient) VerifyPayloadSignature(
	secret string,
	headers map[string]string,
	payload []byte,
) (bool, error) {
	normalizedHeaders := make(map[string]string, len(headers))
	for k, v := range headers {
		normalizedHeaders[strings.ToLower(k)] = v
	}
	webhookId := normalizedHeaders["webhook-id"]
	webhookTimestamp := normalizedHeaders["webhook-timestamp"]
	webhookSignature := normalizedHeaders["webhook-signature"]
	if webhookId == "" || webhookTimestamp == "" || webhookSignature == "" {
		return false, ErrMissingRequiredHeaders
	}
	secretParts := strings.Split(secret, "_")
	if len(secretParts) < 2 {
		return false, ErrInvalidSecret
	}
	secretBytes, err := base64.StdEncoding.DecodeString(secretParts[1])
	if err != nil {
		return false, err
	}
	timestamp, err := verifyTimestamp(webhookTimestamp)
	if err != nil {
		return false, err
	}
	data := fmt.Sprintf("%s.%d.%s", webhookId, timestamp.Unix(), payload)
	computedSignature := computeSignature(secretBytes, data)
	receivedSignatures := strings.Split(webhookSignature, " ")
	for _, versionedSignature := range receivedSignatures {
		signatureParts := strings.Split(versionedSignature, ",")
		if len(signatureParts) < 2 {
			continue
		}
		version := signatureParts[0]
		signature := signatureParts[1]
		if version != webhookSignatureVersion {
			continue
		}
		if hmac.Equal([]byte(signature), []byte(computedSignature)) {
			return true, nil
		}
	}

	return false, ErrInvalidSignature
}

func (s *scalekitClient) VerifyInterceptorPayload(
	secret string,
	headers map[string]string,
	payload []byte,
) (bool, error) {
	return s.VerifyPayloadSignature(secret, headers, payload)
}

func verifyTimestamp(timestampStr string) (*time.Time, error) {
	now := time.Now()
	unixTimestamp, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return nil, err
	}
	timestamp := time.Unix(unixTimestamp, 0)
	if now.Sub(timestamp) > webhookTolerance {
		return nil, ErrMessageTimestampTooOld
	}
	if timestamp.Unix() > now.Add(webhookTolerance).Unix() {
		return nil, ErrMessageTimestampTooNew
	}
	return &timestamp, nil
}

// ValidateToken verifies a JWT's signature using keys from jwksFn, unmarshals the claims
// into T, and checks that the token has a valid, non-expired exp claim.
// Returns ErrTokenRequired if token is empty, ErrMissingExpClaim if exp is absent,
// or ErrTokenExpired if it is in the past. A token whose key ID is not in the key set
// fails with jose.ErrJWKSKidNotFound.
//
// jwksFn is called once per validation and owns any caching: unlike the Scalekit
// client's validation methods, ValidateToken does not fetch the key set again when a
// token names an unknown key ID.
func ValidateToken[T interface{}](ctx context.Context, token string, jwksFn func(context.Context) (*jose.JSONWebKeySet, error)) (*T, error) {
	if token == "" {
		// Join ErrTokenRequired with ErrTokenValidationFailed so callers can rely on either
		// sentinel when handling empty tokens, preserving backward compatibility.
		return nil, errors.Join(ErrTokenRequired, ErrTokenValidationFailed)
	}
	if jwksFn == nil {
		return nil, ErrJwksFunctionRequired
	}
	keySet, err := jwksFn(ctx)
	if err != nil {
		return nil, err
	}
	jws, err := jose.ParseSigned(token, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return nil, err
	}
	return verifyAndDecodeClaims[T](jws, keySet)
}

// verifyAndDecodeClaims verifies jws against keySet, unmarshals the claims into T
// and checks that the token has a valid, non-expired exp claim.
func verifyAndDecodeClaims[T any](jws *jose.JSONWebSignature, keySet *jose.JSONWebKeySet) (*T, error) {
	var claims T
	jwt, err := jws.Verify(keySet)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(jwt, &claims)
	if err != nil {
		return nil, err
	}

	// Check token expiration. Use a typed struct so json.Unmarshal handles
	// the numeric conversion directly — no type assertion needed.
	var expClaims struct {
		Exp *float64 `json:"exp"`
	}
	if err = json.Unmarshal(jwt, &expClaims); err != nil {
		return nil, err
	}
	if expClaims.Exp == nil {
		return nil, ErrMissingExpClaim
	}
	if time.Now().Unix() >= int64(*expClaims.Exp) {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

// validateIssuer returns nil when the issuer check is skipped or the token's iss
// claim exactly equals one of the accepted issuers (options.Issuer plus
// options.Issuers). Otherwise it returns an error wrapping ErrIssuerMismatch.
func validateIssuer(iss string, options *ValidateTokenOptions) error {
	if options.Issuer == "" && len(options.Issuers) == 0 {
		return nil
	}

	allowed := make([]string, 0, len(options.Issuers)+1)
	if options.Issuer != "" {
		allowed = append(allowed, options.Issuer)
	}
	allowed = append(allowed, options.Issuers...)

	// An empty iss (missing claim) must never match a blank configured entry.
	if iss != "" && slices.Contains(allowed, iss) {
		return nil
	}
	if len(allowed) == 1 {
		return fmt.Errorf("%w: token issuer %q does not match expected issuer %q", ErrIssuerMismatch, iss, allowed[0])
	}
	return fmt.Errorf("%w: token issuer %q does not match any expected issuer %q", ErrIssuerMismatch, iss, allowed)
}

func computeSignature(secret []byte, data string) string {
	hash := hmac.New(sha256.New, secret)
	hash.Write([]byte(data))
	signature := hash.Sum(nil)

	return base64.StdEncoding.EncodeToString(signature)
}

func (s *scalekitClient) RefreshAccessToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	if refreshToken == "" {
		return nil, ErrRefreshTokenRequired
	}

	qs := url.Values{}
	qs.Add("refresh_token", refreshToken)
	qs.Add("grant_type", GrantTypeRefreshToken)
	qs.Add("client_id", s.coreClient.clientId)
	if s.coreClient.clientSecret != "" {
		qs.Add("client_secret", s.coreClient.clientSecret)
	}
	authResp, err := s.coreClient.authenticate(ctx, qs)
	if err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  authResp.AccessToken,
		RefreshToken: authResp.RefreshToken,
		ExpiresIn:    authResp.ExpiresIn,
		IdToken:      authResp.IdToken,
	}, nil
}

// GenerateClientToken creates a client-credentials access token.
//
// The options parameter controls the request payload:
//   - ClientID: required OAuth client identifier.
//   - ClientSecret: required OAuth client secret for ClientID.
//   - Scopes: optional scopes sent as a space-delimited "scope" parameter.
func (s *scalekitClient) GenerateClientToken(ctx context.Context, options GenerateClientTokenOptions) (*ClientTokenResponse, error) {
	if options.ClientID == "" {
		return nil, ErrClientIdRequired
	}
	if options.ClientSecret == "" {
		return nil, ErrClientSecretRequired
	}

	qs := url.Values{}
	qs.Add("grant_type", GrantTypeClientCredentials)
	qs.Add("client_id", options.ClientID)
	qs.Add("client_secret", options.ClientSecret)
	if len(options.Scopes) > 0 {
		qs.Add("scope", strings.Join(options.Scopes, " "))
	}

	authResp, err := s.coreClient.authenticate(ctx, qs)
	if err != nil {
		return nil, err
	}
	if authResp.AccessToken == "" {
		return nil, ErrAuthenticationResponseMissingAccessToken
	}

	return &ClientTokenResponse{
		AccessToken: authResp.AccessToken,
		ExpiresIn:   authResp.ExpiresIn,
	}, nil
}

func (s *scalekitClient) GetClientAccessToken(ctx context.Context) (string, error) {
	resp, err := s.GenerateClientToken(ctx, GenerateClientTokenOptions{
		ClientID:     s.coreClient.clientId,
		ClientSecret: s.coreClient.clientSecret,
	})
	if err != nil {
		return "", err
	}
	return resp.AccessToken, nil
}

func (s *scalekitClient) ValidateToken(ctx context.Context, token string) (Claims, error) {
	claims, err := validateTokenWithRefresh[Claims](ctx, token, s.coreClient)
	if err != nil {
		return nil, err
	}
	return *claims, nil
}

func (s *scalekitClient) GetLogoutUrl(options LogoutUrlOptions) (*url.URL, error) {
	qs := url.Values{}

	if options.IdTokenHint != "" {
		qs.Set("id_token_hint", options.IdTokenHint)
	}

	if options.PostLogoutRedirectUri != "" {
		qs.Set("post_logout_redirect_uri", options.PostLogoutRedirectUri)
	}

	if options.State != "" {
		qs.Set("state", options.State)
	}

	parsedUrl, err := url.Parse(fmt.Sprintf("%s/%s", s.coreClient.envUrl, logoutEndpoint))
	if err != nil {
		return nil, err
	}
	parsedUrl.RawQuery = qs.Encode()

	return parsedUrl, nil
}

func unmarshalJson(data []byte, types ...any) error {
	for _, cType := range types {
		err := json.Unmarshal(data, cType)
		if err != nil {
			return err
		}
	}
	return nil
}
