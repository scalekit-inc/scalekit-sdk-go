## ScalekitClient

<details><summary><code>client := <a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">scalekit.NewScalekitClient</a>(envUrl, clientId, clientSecret) -> scalekit.Scalekit</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new Scalekit Go SDK client.

The returned client provides high-level OAuth helpers (authorization URL, token exchange, token validation, webhook verification) and typed sub-clients for resource APIs (organizations, users, sessions, etc.).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "github.com/scalekit-inc/scalekit-sdk-go/v2"

client := scalekit.NewScalekitClient(
  "<SCALEKIT_ENV_URL>",
  "<SCALEKIT_CLIENT_ID>",
  "<SCALEKIT_CLIENT_SECRET>",
)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**envUrl:** `string` - Your Scalekit environment URL (from the dashboard)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - Scalekit client ID

</dd>
</dl>

<dl>
<dd>

**clientSecret:** `string` - Scalekit client secret

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GetAuthorizationUrl</a>(redirectUri, options) -> (*url.URL, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Utility method to generate the OAuth 2.0 authorization URL to initiate the SSO authentication flow.

This method doesn't make any network calls. It returns a fully formed authorization URL that you can redirect users to.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
authURL, err := client.GetAuthorizationUrl(
  "https://yourapp.com/auth/callback",
  scalekit.AuthorizationUrlOptions{
    State:          "random-state-value",
    OrganizationId: "org_123",
  },
)
if err != nil {
  // handle
}

// Redirect user to authURL.String()
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**redirectUri:** `string` - The URL where users will be redirected after authentication (must match a configured redirect URI)

</dd>
</dl>

<dl>
<dd>

**options:** `AuthorizationUrlOptions` - Configuration for the authorization request
- `Scopes []string` - OAuth scopes to request (default: `openid profile email`)
- `State string` - Opaque value to maintain state between request and callback
- `Nonce string` - String value used to associate a client session with an ID Token
- `LoginHint string` - Hint about the login identifier the user might use
- `DomainHint string` - Domain hint to identify which organization's IdP to use
- `ConnectionId string` - Specific SSO connection ID to use for authentication
- `OrganizationId string` - Organization ID to authenticate against
- `Provider string` - Social login provider (e.g., `google`, `github`, `microsoft`)
- `CodeChallenge string` - PKCE code challenge
- `CodeChallengeMethod string` - Method used to generate the code challenge (e.g., `S256`)
- `Prompt string` - Controls authentication behavior (e.g., `login`, `consent`)

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">AuthenticateWithCode</a>(ctx, code, redirectUri, options) -> (*AuthenticationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Exchanges an authorization code for tokens and user information.

Call this in your redirect handler after receiving the `code` query parameter.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.AuthenticateWithCode(
  ctx,
  code,
  "https://yourapp.com/auth/callback",
  scalekit.AuthenticationOptions{},
)
if err != nil {
  // handle
}

accessToken := resp.AccessToken
user := resp.User
_ = accessToken
_ = user
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**code:** `string` - The authorization code received in the callback URL

</dd>
</dl>

<dl>
<dd>

**redirectUri:** `string` - The same redirect URI used in `GetAuthorizationUrl` (must match exactly)

</dd>
</dl>

<dl>
<dd>

**options:** `AuthenticationOptions`
- `CodeVerifier string` - PKCE code verifier (required if PKCE was used)

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GetIdpInitiatedLoginClaims</a>(ctx, idpInitiatedLoginToken) -> (*IdpInitiatedLoginClaims, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Extracts and validates claims from an IdP-initiated login token.

Use this method when handling IdP-initiated SSO flows, where authentication is initiated from the identity provider’s portal instead of your application.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
claims, err := client.GetIdpInitiatedLoginClaims(ctx, idpInitiatedLoginToken)
if err != nil {
  // handle
}

// claims.ConnectionID, claims.OrganizationID, claims.LoginHint, claims.RelayState
_ = claims
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**idpInitiatedLoginToken:** `string` - The token received via IdP-initiated login

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GetAccessTokenClaims</a>(ctx, accessToken) -> (*AccessTokenClaims, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Parses and validates an access token and returns its claims.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
claims, err := client.GetAccessTokenClaims(ctx, accessToken)
if err != nil {
  // handle
}
_ = claims
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**accessToken:** `string` - The JWT access token

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">ValidateAccessToken</a>(ctx, accessToken) -> (bool, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Validates an access token (including expiration checks) and returns whether it is valid.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
ok, err := client.ValidateAccessToken(ctx, accessToken)
if err != nil {
  // invalid
}
_ = ok
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**accessToken:** `string` - The JWT access token

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">RefreshAccessToken</a>(ctx, refreshToken) -> (*TokenResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Exchanges a refresh token for a new access token (and optionally a new refresh token).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
tokens, err := client.RefreshAccessToken(ctx, refreshToken)
if err != nil {
  // handle
}
_ = tokens.AccessToken
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**refreshToken:** `string` - The refresh token

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GetLogoutUrl</a>(options) -> (*url.URL, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates a logout URL for OIDC logout flows.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
logoutURL, err := client.GetLogoutUrl(scalekit.LogoutUrlOptions{
  IdTokenHint:           idToken,
  PostLogoutRedirectUri: "https://yourapp.com/",
  State:                "state",
})
if err != nil {
  // handle
}
_ = logoutURL
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**options:** `LogoutUrlOptions`
- `IdTokenHint string`
- `PostLogoutRedirectUri string`
- `State string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">VerifyWebhookPayload</a>(secret, headers, payload) -> (bool, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Verifies a Scalekit webhook payload signature using `webhook-id`, `webhook-timestamp`, and `webhook-signature` headers.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
valid, err := client.VerifyWebhookPayload(
  "whsec_...",
  map[string]string{
    "webhook-id":        "webhook_123",
    "webhook-timestamp": "1730000000",
    "webhook-signature": "v1,base64sig",
  },
  []byte(`{"event":"user.created","data":{"id":"123"}}`),
)
if err != nil {
  // handle
}
_ = valid
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**secret:** `string` - Your webhook signing secret (e.g. `whsec_...`)

</dd>
</dl>

<dl>
<dd>

**headers:** `map[string]string` - Request headers containing webhook signature fields

</dd>
</dl>

<dl>
<dd>

**payload:** `[]byte` - Raw request body

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">VerifyInterceptorPayload</a>(secret, headers, payload) -> (bool, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Verifies an interceptor payload signature. Uses the same signature format as webhooks.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
valid, err := client.VerifyInterceptorPayload(secret, headers, payload)
if err != nil {
  // handle
}
_ = valid
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**secret:** `string`

</dd>
</dl>

<dl>
<dd>

**headers:** `map[string]string`

</dd>
</dl>

<dl>
<dd>

**payload:** `[]byte`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Connection</a>() -> scalekit.Connection</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Connections client (`client.Connection()`), used to manage and query SSO connections.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Organization</a>() -> scalekit.Organization</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Organizations client (`client.Organization()`), used to manage organizations (tenants).
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">User</a>() -> scalekit.UserService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Users client (`client.User()`), used to manage users and memberships.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Domain</a>() -> scalekit.Domain</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Domains client (`client.Domain()`), used to manage and query domains for organizations.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Directory</a>() -> scalekit.Directory</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Directories client (`client.Directory()`), used to list directories and directory users/groups (SCIM/Directory Sync).
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Session</a>() -> scalekit.SessionService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Sessions client (`client.Session()`), used to list and revoke sessions.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Role</a>() -> scalekit.RoleService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Roles client (`client.Role()`), used to manage roles and organization roles.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Permission</a>() -> scalekit.PermissionService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Permissions client (`client.Permission()`), used to manage permissions and role-permission relationships.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Passwordless</a>() -> scalekit.PasswordlessService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Passwordless client (`client.Passwordless()`), used for passwordless email flows (OTP / magic link).
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">WebAuthn</a>() -> scalekit.WebAuthnService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the WebAuthn client (`client.WebAuthn()`), used to manage passkey credentials.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Auth</a>() -> scalekit.AuthService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Auth client (`client.Auth()`), used for Auth gRPC helper methods (e.g. update login user details).
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Client</a>() -> scalekit.ClientService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Client service (`client.Client()`), used to manage OIDC application clients and client secrets in the environment.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Resources</a>() -> scalekit.ResourceService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the Resource service (`client.Resources()`), used to list and revoke the end-user consents granted against a resource, such as an MCP server.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">Token</a>() -> scalekit.TokenService</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns the API token service (`client.Token()`), used to create, validate, list, and revoke organization API tokens.
</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">ValidateTokenWithOptions</a>(ctx, token, options) -> (bool, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Validates a signed JWT (access token or ID token) and enforces optional checks such as issuer, audience and scope validation. The token is valid for the issuer check if its `iss` claim exactly equals **any** accepted issuer (`Issuer` and/or any entry of `Issuers`; no trailing-slash normalization).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
valid, err := client.ValidateTokenWithOptions(ctx, accessToken, &scalekit.ValidateTokenOptions{
  Audience: []string{"my-api"},
  Scopes:   []string{"read", "write"},
  // Trust both the base issuer and a resource-bound issuer
  Issuers: []string{
    "https://your-env.scalekit.dev",
    "https://your-env.scalekit.dev/resources/res_123",
  },
})
if err != nil {
  // handle
}
_ = valid
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**token:** `string` - The JWT token to validate

</dd>
</dl>

<dl>
<dd>

**options:** `*ValidateTokenOptions`
- `Audience []string` - Optional set of accepted aud claim values
- `Scopes []string` - Optional set of scopes that must be present in the token
- `Issuer string` - Optional expected issuer; when non-empty, validation fails unless it matches the token's iss claim
- `Issuers []string` - Optional set of accepted issuers; the token is valid if its iss claim exactly equals any entry. Combined with `Issuer`, the accepted set is both. Leaving both unset (or `Issuers` empty with `Issuer` empty) skips the issuer check; a non-empty `Issuers` is always enforced, even if its entries are blank, so configuration built from unset values fails closed. A token with no iss claim never matches

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">ValidateToken</a>(ctx, token) -> (Claims, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Validates the token signature and expiry, then returns all claims as a Claims map.
For strongly-typed claim structs use the package-level generic `ValidateToken[T]` function directly.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
claims, err := client.ValidateToken(ctx, idToken)
if err != nil {
  // handle
}
_ = claims
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**token:** `string` - The JWT token to validate

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GeneratePKCEConfiguration</a>(options) -> (*PKCEConfiguration, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates PKCE code verifier and challenge for OAuth authorization code flow.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
pkce, err := client.GeneratePKCEConfiguration(scalekit.PKCEOptions{
  VerifierLength: 64,
})
if err != nil {
  // handle
}

// Use pkce.CodeVerifier in token exchange
// Use pkce.CodeChallenge and pkce.CodeChallengeMethod in authorization URL
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

**options:** `PKCEOptions`
- `CodeChallengeMethod string` - Optional: defaults to "S256"
- `VerifierLength int` - Optional: generated code verifier length (43-128, defaults to 64)
- `CodeVerifier string` - Optional: precomputed code verifier

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">WithSecret</a>(clientSecret) -> scalekit.Scalekit</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Returns a new Scalekit client instance with a different client secret.
Useful when you need to make calls with different credentials in the same application.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
clientWithNewSecret := client.WithSecret("new_client_secret")
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**clientSecret:** `string` - New client secret to use

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GenerateClientToken</a>(ctx, options) -> (*ClientTokenResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a client-credentials access token using the OAuth client credentials grant type.
Use this for service-to-service authentication without user context.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.GenerateClientToken(ctx, scalekit.GenerateClientTokenOptions{
  ClientID:     "service_client_id",
  ClientSecret: "service_client_secret",
  Scopes:       []string{"read", "write"},
})
if err != nil {
  // handle
}
_ = resp.AccessToken
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>

<dl>
<dd>

**options:** `GenerateClientTokenOptions`
- `ClientID string` - Required: OAuth client identifier
- `ClientSecret string` - Required: OAuth client secret
- `Scopes []string` - Optional: scopes to request

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/scalekit.go">GetClientAccessToken</a>(ctx) -> (string, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates an access token using the client credentials of the current client.
Convenience method that calls `GenerateClientToken` with the client's configured credentials.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
accessToken, err := client.GetClientAccessToken(ctx)
if err != nil {
  // handle
}
_ = accessToken
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context for cancellation and timeout propagation

</dd>
</dl>
</dd>
</dl>
</details>

## Clients

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">CreateClient</a>(ctx, client) -> (*CreateClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new OIDC client in the environment.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  clients "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/clients"
)

created, err := client.Client().CreateClient(ctx, &clients.CreateClient{
  Name:                   "My Application",
  ClientType:             "WEB_APP",
  PostLoginUris:          []string{"https://myapp.com/callback"},
  PostLogoutRedirectUris: []string{"https://myapp.com/logout"},
})
if err != nil {
  // handle
}
_ = created.Client
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**client:** `*clients.CreateClient` (package `pkg/grpc/scalekit/v1/clients`)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">GetClient</a>(ctx, clientId) -> (*GetClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an OIDC client by client ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
got, err := client.Client().GetClient(ctx, "client_123")
if err != nil {
  // handle
}
_ = got.Client
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">ListClients</a>(ctx, options) -> (*ListClientsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists OIDC clients in the environment with optional pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
clients, err := client.Client().ListClients(ctx, &scalekit.ListClientsOptions{
  PageSize:  10,
  PageToken: "",
})
if err != nil {
  // handle
}
for _, c := range clients.Clients {
  _ = c
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**options:** `*ListClientsOptions` - Pass `nil` to use server defaults
- `PageSize uint32`
- `PageToken string`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">UpdateClient</a>(ctx, clientId, client, mask) -> (*UpdateClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an OIDC client by client ID with field mask for partial updates.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  clients "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/clients"
  "google.golang.org/protobuf/types/known/fieldmaskpb"
)

updated, err := client.Client().UpdateClient(ctx, "client_123", &clients.UpdateClient{
  Name: "Updated Name",
}, &fieldmaskpb.FieldMask{
  Paths: []string{"name"},
})
if err != nil {
  // handle
}
_ = updated.Client
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string`

</dd>
</dl>

<dl>
<dd>

**client:** `*clients.UpdateClient`

</dd>
</dl>

<dl>
<dd>

**mask:** `*fieldmaskpb.FieldMask` - Field mask specifying which fields to update

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">DeleteClient</a>(ctx, clientId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an OIDC client by client ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Client().DeleteClient(ctx, "client_123"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">CreateClientSecret</a>(ctx, clientId) -> (*CreateClientSecretResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new client secret for an OIDC client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
secret, err := client.Client().CreateClientSecret(ctx, "client_123")
if err != nil {
  // handle
}
// Save the returned secret immediately; it may not be shown again.
_ = secret.Secret
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Client().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/clients.go">DeleteClientSecret</a>(ctx, clientId, secretId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a specific client secret from an OIDC client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Client().DeleteClientSecret(ctx, "client_123", "secret_456"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string`

</dd>
</dl>

<dl>
<dd>

**secretId:** `string`

</dd>
</dl>
</dd>
</dl>
</details>

## Resources

Manage the resource clients scoped to a resource (such as an MCP server), and access the consents your end users grant against one. A consent records that one end user allowed a specific resource client to act on their behalf. Each consent identifies the user by `ExternalUserId` — the identifier your application supplied when the consent was granted.

Access via `client.Resources()`.

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">GetResource</a>(ctx, resourceId) -> (*GetResourceResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a single resource by id.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "fmt"

got, err := client.Resources().GetResource(ctx, "res_123")
if err != nil {
  // handle
}
fmt.Println(got.Resource)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource to fetch (format: res_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">ListResources</a>(ctx, resourceType, options) -> (*ListResourcesResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists resources of a given type in the environment, with pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "fmt"

list, err := client.Resources().ListResources(ctx, scalekit.ResourceTypeMcpServer, scalekit.ListResourcesOptions{
  PageSize: 20,
})
if err != nil {
  // handle
}
for _, res := range list.Resources {
  fmt.Println(res)
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceType:** `scalekit.ResourceType` - The resource type to filter by (e.g. `scalekit.ResourceTypeMcpServer`)

</dd>
</dl>

<dl>
<dd>

**options:** `scalekit.ListResourcesOptions` - Optional pagination
- `PageSize uint32` - Page size, max 30
- `PageToken string` - Pagination cursor

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">CreateResourceClient</a>(ctx, resourceId, client) -> (*CreateResourceClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a resource client.

Returns the created `Client` and a `PlainSecret` — the plaintext client secret, only available at creation time.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  "fmt"

  clients "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/clients"
)

resource, err := client.Resources().GetResource(ctx, "res_123")
if err != nil {
  // handle
}
var allowedScopes []string
for _, s := range resource.Resource.Scopes {
  if s.Enabled {
    allowedScopes = append(allowedScopes, s.Name)
  }
}
fmt.Println(allowedScopes)

created, err := client.Resources().CreateResourceClient(ctx, "res_123", &clients.ResourceClient{
  Name:   "My Resource Client",
  Scopes: allowedScopes,
})
if err != nil {
  // handle
}
fmt.Println(created.Client.ClientId, created.PlainSecret)
```

`client` also accepts `Description`, `CustomClaims`, `Expiry` and `RedirectUris` — see Parameters below.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource to create the client for (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**client:** `*clients.ResourceClient` (package `pkg/grpc/scalekit/v1/clients`) - Client properties
- `Name string` - Human-readable name for the client. Defaults to "Resource Client" if omitted.
- `Description string` - Optional description
- `Scopes []string` - Scopes to grant. These scopes should be the same or subset of the scopes available for the resource.
- `Audience []string` - Not settable through this SDK. Audience is always server-determined; a non-empty value returns `ErrAudienceNotSettable`.
- `CustomClaims []*clients.CustomClaim` - Custom claims to embed in access tokens, as `{Key, Value}` pairs.
- `Expiry int64` - Access token lifetime in seconds. Defaults to the resource's configured expiry, or one day.
- `RedirectUris []string` - Allowed redirect URIs, for a pre-registered (non-DCR) client

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">GetResourceClient</a>(ctx, resourceId, clientId) -> (*GetResourceClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a single resource client, along with the end-users who have
granted it consent.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "fmt"

got, err := client.Resources().GetResourceClient(ctx, "res_123", "m2m_456")
if err != nil {
  // handle
}
fmt.Println(got.Client.Name)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource the client must belong to (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - The client ID (format: m2m_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">ListResourceClients</a>(ctx, resourceId) -> (*ListResourceClientsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists resource clients.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "fmt"

list, err := client.Resources().ListResourceClients(ctx, "res_123")
if err != nil {
  // handle
}
fmt.Println(list.TotalDcrClients, list.TotalStaticClients)
for _, c := range list.Clients {
  fmt.Println(c.ClientId, c.Name)
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource whose clients to list (format: res_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">UpdateResourceClient</a>(ctx, resourceId, clientId, options) -> (*UpdateResourceClientResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a resource client.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import "fmt"

resource, err := client.Resources().GetResource(ctx, "res_123")
if err != nil {
  // handle
}
var allowedScopes []string
for _, s := range resource.Resource.Scopes {
  if s.Enabled {
    allowedScopes = append(allowedScopes, s.Name)
  }
}
fmt.Println(allowedScopes)

newName := "Updated Name"
updated, err := client.Resources().UpdateResourceClient(ctx, "res_123", "m2m_456", scalekit.UpdateResourceClientOptions{
  Name:   &newName,
  Scopes: &allowedScopes,
})
if err != nil {
  // handle
}
fmt.Println(updated.Client.Name, updated.Client.Scopes)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource the client must belong to (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - The client ID to update (format: m2m_xxxxx)

</dd>
</dl>

<dl>
<dd>

**options:** `scalekit.UpdateResourceClientOptions` - Fields to change; a `nil` field is left alone
- `Name *string` - Updated name. An empty string is a no-op server-side, not a clear.
- `Description *string` - Updated description. An empty string is a no-op server-side, not a clear.
- `Scopes *[]string` - Updated scopes (replaces existing; set to an empty, non-nil slice to clear). These scopes should be the same or subset of the scopes available for the resource.
- `CustomClaims *[]*clients.CustomClaim` - Custom claims to set (replaces existing; set to an empty, non-nil slice to clear), as `{Key, Value}` pairs.
- `Expiry *int64` - Updated access token lifetime in seconds
- `RedirectUris *[]string` - Updated redirect URIs (replaces existing; set to an empty, non-nil slice to clear)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">DeleteResourceClient</a>(ctx, resourceId, clientId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes resource clients. Returns an error if the client is missing or scoped to a different resource.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Resources().DeleteResourceClient(ctx, "res_123", "m2m_456")
if err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource the client must belong to (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - The client ID to delete (format: m2m_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">CreateResourceClientSecret</a>(ctx, resourceId, clientId) -> (*CreateClientSecretResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new secret for a resource client. Only 2 client secrets are recommended to exist at a given point in time - use `DeleteResourceClientSecret` to remove an existing one first if you need more.

The plaintext client secret is only ever returned here, at creation time.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
created, err := client.Resources().CreateResourceClientSecret(ctx, "res_123", "m2m_456")
if err != nil {
  // handle
}
_ = created.PlainSecret
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource the client must belong to (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - The client ID to create a secret for (format: m2m_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">DeleteResourceClientSecret</a>(ctx, resourceId, clientId, secretId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Permanently deletes a secret from a resource client. A client must always keep at least 1 secret - calling this on a client's last remaining secret returns an error.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Resources().DeleteResourceClientSecret(ctx, "res_123", "m2m_456", "sec_789")
if err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` - The resource the client must belong to (format: res_xxxxx)

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` - The client ID the secret belongs to (format: m2m_xxxxx)

</dd>
</dl>

<dl>
<dd>

**secretId:** `string` - The secret ID to delete (format: sks_xxxxx)

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">ListUserConsents</a>(ctx, resourceId, options) -> (*ListResourceUserConsentsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists the end-user consents granted against a resource, with pagination. Use this to audit who authorized a client, and to find the `consentId` you need before revoking.

Filter in one of three ways. Pass `ConsentIds` to fetch specific consents by ID, for example to find the `ClientId` you need to revoke a consent you already hold the ID of. Pass `UserIds` to match external user IDs exactly and case-sensitively. Pass `Search` for a case-insensitive substring match. When you give more than one, the priority is `ConsentIds`, then `UserIds`, then `Search`, and the lower-priority ones are ignored without an error. Blank-only `ConsentIds` values are ignored, so the next filter applies instead.

When you filter by `ConsentIds`, check that every returned `Id` is one you asked for before you revoke anything. A server that predates this filter ignores it and returns the unfiltered first page. Do not combine `ConsentIds` with `UserIds` as an ownership check, because `ConsentIds` overrides `UserIds`. Compare `ExternalUserId` on the returned consent instead.

Consents with `Id`, `ExternalUserId`, `ClientId`, `ClientName`, `Scopes`, and `GrantedAt`, plus `TotalSize` and the `NextPageToken` / `PrevPageToken` cursors.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
consents, err := client.Resources().ListUserConsents(ctx, "res_142145647087190278", scalekit.ListUserConsentsOptions{
  PageSize:   10,
  ConsentIds: []string{"usrcnst_102709535608668163", "usrcnst_102709535608668164"},
})
if err != nil {
  // handle
}

for _, consent := range consents.GetConsents() {
  fmt.Println(consent.GetId(), consent.GetExternalUserId(), consent.GetClientName())
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**resourceId:** `string` — the resource to list consents for (format: `res_xxxxx`). Required.

</dd>
</dl>

<dl>
<dd>

**options:** `ListUserConsentsOptions` — `Search` (case-insensitive substring match on external user IDs), `PageSize` (max 30), `PageToken`, `UserIds` (exact match, max 25; ignored when `ConsentIds` is set; takes precedence over `Search`), `ConsentIds` (exact match on consent IDs, format `usrcnst_xxxxx`, max 25 distinct; IDs that do not exist or belong to another resource are omitted; takes precedence over `UserIds` and `Search`).

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Resources().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/resource.go">RevokeUserConsent</a>(ctx, clientId, consentId) -> (*RevokeUserConsentResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes a single end-user consent held by a resource client.

Deletes the consent, so the client is prompted for consent again on its next authorization attempt, and revokes every active refresh token issued to that client for the same user. Access tokens already issued stay valid until they expire.

Note that `clientId` is the resource client that holds the consent (format: `m2m_xxxxx`), not the resource id. This matches the underlying route `DELETE /clients/{client_id}/consents/{consent_id}`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if _, err := client.Resources().RevokeUserConsent(ctx, "m2m_142145647087190278", "usrcnst_142145647087190278"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**clientId:** `string` — the resource client holding the consent (format: `m2m_xxxxx`). Required.

</dd>
</dl>

<dl>
<dd>

**consentId:** `string` — the consent to revoke (format: `usrcnst_xxxxx`). Required.

</dd>
</dl>
</dd>
</dl>
</details>

## Organizations

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">CreateOrganization</a>(ctx, name, options) -> (*CreateOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new organization (tenant).

Organizations represent your B2B customers. Use `ExternalId` to map Scalekit organizations to your internal identifiers.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  "context"
  "fmt"

  "github.com/scalekit-inc/scalekit-sdk-go/v2"
)

ctx := context.Background()
org, err := client.Organization().CreateOrganization(ctx, "Acme Corporation", scalekit.CreateOrganizationOptions{
  ExternalId: "customer_12345",
  Metadata: map[string]string{
    "source": "signup",
  },
})
if err != nil {
  // handle
}

fmt.Println("Organization ID:", org.Organization.Id)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context` - Request context

</dd>
</dl>

<dl>
<dd>

**name:** `string` - Display name for the organization

</dd>
</dl>

<dl>
<dd>

**options:** `CreateOrganizationOptions`
- `ExternalId string`
- `Metadata map[string]string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">ListOrganization</a>(ctx, options) -> (*ListOrganizationsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves a paginated list of organizations in your environment.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
// Paginate through all organizations
orgs, err := client.Organization().ListOrganization(ctx, &scalekit.ListOrganizationOptions{
  PageSize:  10,
  PageToken: "",
})
if err != nil {
  // handle
}
for _, org := range orgs.Organizations {
  _ = org.Id
}

// Use server defaults
orgs, err = client.Organization().ListOrganization(ctx, nil)
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**options:** `*ListOrganizationOptions` — all fields optional; pass `nil` to use server defaults.
- `PageSize uint32` — number of results per page (0 = server default)
- `PageToken string` — cursor from a previous response's `NextPageToken`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">GetOrganization</a>(ctx, id) -> (*GetOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an organization by Scalekit organization ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
org, err := client.Organization().GetOrganization(ctx, "org_123")
if err != nil {
  // handle
}
_ = org.Organization
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Scalekit organization ID

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">GetOrganizationByExternalId</a>(ctx, externalId) -> (*GetOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an organization by your external ID (if set).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
org, err := client.Organization().GetOrganizationByExternalId(ctx, "customer_12345")
if err != nil {
  // handle
}
_ = org.Organization
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**externalId:** `string` - Your system’s organization identifier

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">UpdateOrganization</a>(ctx, id, organization) -> (*UpdateOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an organization by Scalekit organization ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
updated, err := client.Organization().UpdateOrganization(
  ctx,
  "org_123",
  &organizations.UpdateOrganization{
    DisplayName: func() *string { s := "Updated name"; return &s }(),
  },
)
if err != nil {
  // handle
}
_ = updated.Organization
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Scalekit organization ID

</dd>
</dl>

<dl>
<dd>

**organization:** `*organizationsv1.UpdateOrganization` - Fields to update

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">UpdateOrganizationByExternalId</a>(ctx, externalId, organization) -> (*UpdateOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an organization by your external ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
updated, err := client.Organization().UpdateOrganizationByExternalId(
  ctx,
  "customer_12345",
  &organizations.UpdateOrganization{
    DisplayName: func() *string { s := "Updated name"; return &s }(),
  },
)
if err != nil {
  // handle
}
_ = updated.Organization
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**externalId:** `string`

</dd>
</dl>

<dl>
<dd>

**organization:** `*organizationsv1.UpdateOrganization`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">DeleteOrganization</a>(ctx, id) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an organization by Scalekit organization ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Organization().DeleteOrganization(ctx, "org_123"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">GeneratePortalLink</a>(ctx, organizationId) -> (*organizationsv1.Link, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Generates an admin portal link for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
link, err := client.Organization().GeneratePortalLink(ctx, "org_123")
if err != nil {
  // handle
}
_ = link.Url
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">UpdateOrganizationSettings</a>(ctx, id, settings) -> (*GetOrganizationResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates organization settings (feature toggles).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Organization().UpdateOrganizationSettings(ctx, "org_123", scalekit.OrganizationSettings{
  Features: []scalekit.Feature{
    {Name: "sso", Enabled: true},
    {Name: "dir_sync", Enabled: true},
  },
})
if err != nil {
  // handle
}
_ = resp.Organization.Settings
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Scalekit organization ID

</dd>
</dl>

<dl>
<dd>

**settings:** `OrganizationSettings`
- `Features []Feature` where `Feature` is `{ Name string; Enabled bool }`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">UpsertUserManagementSettings</a>(ctx, organizationId, settings) -> (*organizationsv1.OrganizationUserManagementSettings, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates or updates user management settings for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
maxUsers := int32(150)
settings, err := client.Organization().UpsertUserManagementSettings(
  ctx,
  "org_123",
  scalekit.OrganizationUserManagementSettings{
    MaxAllowedUsers: &maxUsers,
  },
)
if err != nil {
  // handle
}
_ = settings.MaxAllowedUsers
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**settings:** `OrganizationUserManagementSettings`
- `MaxAllowedUsers *int32`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">GetOrganizationSessionPolicy</a>(ctx, organizationId) -> (*OrganizationSessionPolicySettings, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Retrieves the session policy for an organization. Returns `PolicySource = SessionPolicySourceApplication` when the organization inherits application-level defaults, or `PolicySource = SessionPolicySourceCustom` with the configured timeout values when a custom policy is active.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
policy, err := client.Organization().GetOrganizationSessionPolicy(ctx, "org_123")
if err != nil {
  // handle
}
if policy.PolicySource == scalekit.SessionPolicySourceCustom {
  _ = policy.AbsoluteSessionTimeout.GetValue()
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Organization().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/organization.go">UpdateOrganizationSessionPolicy</a>(ctx, organizationId, policy) -> (*OrganizationSessionPolicySettings, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sets a custom session policy for an organization or reverts it to application defaults. Pass `PolicySource: SessionPolicySourceApplication` to revert. Pass `PolicySource: SessionPolicySourceCustom` with timeout values to activate a custom policy. The system applies the stricter of application and organization values at session creation time.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
// Set a custom policy
timeout := int32(360)
idleTimeout := int32(60)
idleEnabled := true
policy, err := client.Organization().UpdateOrganizationSessionPolicy(ctx, "org_123", scalekit.OrganizationSessionPolicy{
  PolicySource:               scalekit.SessionPolicySourceCustom,
  AbsoluteSessionTimeout:     &timeout,
  AbsoluteSessionTimeoutUnit: scalekit.TimeUnitMinutes,
  IdleSessionTimeoutEnabled:  &idleEnabled,
  IdleSessionTimeout:         &idleTimeout,
  IdleSessionTimeoutUnit:     scalekit.TimeUnitMinutes,
})
if err != nil {
  // handle
}
_ = policy

// Revert to application defaults
reverted, err := client.Organization().UpdateOrganizationSessionPolicy(ctx, "org_123", scalekit.OrganizationSessionPolicy{
  PolicySource: scalekit.SessionPolicySourceApplication,
})
if err != nil {
  // handle
}
_ = reverted
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>

<dl>
<dd>

**policy:** `OrganizationSessionPolicy`
- `PolicySource SessionPolicySource` - `SessionPolicySourceApplication` or `SessionPolicySourceCustom`
- `AbsoluteSessionTimeout *int32` - Absolute timeout value (required when CUSTOM)
- `AbsoluteSessionTimeoutUnit TimeUnit` - `TimeUnitMinutes`, `TimeUnitHours`, or `TimeUnitDays`
- `IdleSessionTimeoutEnabled *bool` - Whether idle timeout is enabled (optional)
- `IdleSessionTimeout *int32` - Idle timeout value (optional)
- `IdleSessionTimeoutUnit TimeUnit` - Unit for idle timeout (optional)

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Connections

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">CreateConnection</a>(ctx, organizationId, connection) -> (*CreateConnectionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new SSO connection for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  connectionsv1 "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/connections"
)

created, err := client.Connection().CreateConnection(ctx, "org_123", &connectionsv1.CreateConnection{
  Provider:    connectionsv1.ConnectionProvider_OKTA,
  Type:        connectionsv1.ConnectionType_SAML,
  ProviderKey: "my-okta-connection",
})
if err != nil {
  // handle
}
_ = created.Connection
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>

<dl>
<dd>

**connection:** `*connectionsv1.CreateConnection`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">DeleteConnection</a>(ctx, organizationId, id) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a connection by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Connection().DeleteConnection(ctx, "org_123", "conn_456"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Connection ID

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">GetConnection</a>(ctx, organizationId, id) -> (*GetConnectionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a connection by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
conn, err := client.Connection().GetConnection(ctx, "org_123", "conn_123")
if err != nil {
  // handle
}
_ = conn.Connection
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Connection ID

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">ListConnectionsByDomain</a>(ctx, domain) -> (*ListConnectionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists connections that match a given domain (e.g. to support domain discovery for SSO).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
conns, err := client.Connection().ListConnectionsByDomain(ctx, "acme.com")
if err != nil {
  // handle
}
_ = conns.Connections
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**domain:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">ListConnections</a>(ctx, organizationId) -> (*ListConnectionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists all connections for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
conns, err := client.Connection().ListConnections(ctx, "org_123")
if err != nil {
  // handle
}
_ = conns.Connections
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">EnableConnection</a>(ctx, organizationId, id) -> (*ToggleConnectionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Enables a connection for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Connection().EnableConnection(ctx, "org_123", "conn_123")
if err != nil {
  // handle
}
_ = resp.Enabled
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**id:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Connection().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/connection.go">DisableConnection</a>(ctx, organizationId, id) -> (*ToggleConnectionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disables a connection for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Connection().DisableConnection(ctx, "org_123", "conn_123")
if err != nil {
  // handle
}
_ = resp.Enabled
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**id:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Users

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">ListUsers</a>(ctx, options) -> (*ListUsersResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists users across the environment with optional pagination. Pass `nil` options to use server defaults.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
users, err := client.User().ListUsers(ctx, &scalekit.ListUsersOptions{
  PageSize:  50,
  PageToken: "",
})
if err != nil {
  // handle
}
for _, u := range users.Users {
  _ = u
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**options:** `*ListUsersOptions` - Pass `nil` to use server defaults
- `PageSize uint32`
- `PageToken string`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">ListOrganizationUsers</a>(ctx, organizationId, options) -> (*ListOrganizationUsersResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists users in an organization (paginated).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
users, err := client.User().ListOrganizationUsers(ctx, "org_123", &scalekit.ListUsersOptions{
  PageSize:  10,
  PageToken: "",
})
if err != nil {
  // handle
}
_ = users.Users
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**options:** `*ListUsersOptions`
- `PageSize uint32`
- `PageToken string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">SearchUsers</a>(ctx, query, options) -> (*SearchUsersResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Searches the users of the environment, newest first. A search with no match returns an empty `Users` list and `TotalSize` 0, not an error. Server errors are returned as `*connect.Error` (for example `connect.CodeInvalidArgument` for a query outside 3 to 100 characters, a page size above 30, or a malformed page token).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.User().SearchUsers(ctx, "example.com", &scalekit.SearchUsersOptions{
  PageSize: 10,
})
if err != nil {
  // handle
}
for _, u := range resp.GetUsers() {
  fmt.Println(u.GetId(), u.GetEmail())
}
// Next page: pass resp.GetNextPageToken() as PageToken with the same query.
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**query:** `string` - Required (empty returns `ErrQueryRequired`). The server accepts 3 to 100 characters and returns `InvalidArgument` otherwise. A complete user ID (`usr_...`) matches only that user; any other value matches users whose external ID equals it exactly (case-sensitive) or whose email contains it (case-insensitive)

</dd>
</dl>

<dl>
<dd>

**options:** `*SearchUsersOptions` - Pass `nil` for the first page with the server default page size
- `PageSize int` - Optional: users per page. `0` uses the server default (10); the server accepts at most 30. Negative values, or values above the `uint32` range, return `ErrInvalidPageSize` before any request
- `PageToken string` - Optional: `NextPageToken` or `PrevPageToken` from a previous response to the same search

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">SearchOrganizationUsers</a>(ctx, organizationID, query, options) -> (*SearchOrganizationUsersResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Searches the members of one organization, newest first, with the same matching rules as `SearchUsers`. An organization that does not exist returns an empty `Users` list, not a `NotFound` error. A malformed organization ID returns a `*connect.Error` with `connect.CodeInvalidArgument`.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.User().SearchOrganizationUsers(ctx, "org_123", "jane", nil)
if err != nil {
  // handle
}
for _, u := range resp.GetUsers() {
  fmt.Println(u.GetId(), u.GetEmail())
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationID:** `string` - Required (empty returns `ErrOrganizationIdRequired`). The organization whose members are searched

</dd>
</dl>

<dl>
<dd>

**query:** `string` - Required (empty returns `ErrQueryRequired`). The server accepts 3 to 100 characters and returns `InvalidArgument` otherwise. A complete user ID (`usr_...`) matches only that user; any other value matches users whose external ID equals it exactly (case-sensitive) or whose email contains it (case-insensitive)

</dd>
</dl>

<dl>
<dd>

**options:** `*SearchUsersOptions` - Pass `nil` for the first page with the server default page size
- `PageSize int` - Optional: users per page. `0` uses the server default (10); the server accepts at most 30. Negative values, or values above the `uint32` range, return `ErrInvalidPageSize` before any request
- `PageToken string` - Optional: `NextPageToken` or `PrevPageToken` from a previous response to the same search

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">GetUser</a>(ctx, userId) -> (*GetUserResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a user by user ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
user, err := client.User().GetUser(ctx, "usr_123")
if err != nil {
  // handle
}
_ = user.User
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">UpdateUser</a>(ctx, userId, updateUser) -> (*UpdateUserResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a user by user ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
firstName := "Test"
lastName := "User"
name := "Test User"
locale := "en-US"

updated, err := client.User().UpdateUser(ctx, "usr_123", &users.UpdateUser{
  UserProfile: &users.UpdateUserProfile{
    FirstName: &firstName,
    LastName:  &lastName,
    Name:      &name,
    Locale:    &locale,
  },
})
if err != nil {
  // handle
}
_ = updated.User
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>

<dl>
<dd>

**updateUser:** `*usersv1.UpdateUser`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">CreateUserAndMembership</a>(ctx, organizationId, user, sendInvitationEmail) -> (*CreateUserAndMembershipResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a user and adds them to an organization with a membership.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
created, err := client.User().CreateUserAndMembership(ctx, "org_123", &users.CreateUser{
  Email: "test.user@example.com",
  Metadata: map[string]string{
    "source": "test",
  },
}, true)
if err != nil {
  // handle
}
_ = created.User.Id
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**user:** `*usersv1.CreateUser`

</dd>
</dl>

<dl>
<dd>

**sendInvitationEmail:** `bool` - Whether to send an invitation email for the created user

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">DeleteUser</a>(ctx, userId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a user by user ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.User().DeleteUser(ctx, "usr_123"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">CreateMembership</a>(ctx, organizationId, userId, membership, sendInvitationEmail) -> (*CreateMembershipResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a membership for an existing user in an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.User().CreateMembership(ctx, "org_123", "usr_123", &users.CreateMembership{
  Roles: []*commons.Role{{Name: "admin"}},
  Metadata: map[string]string{
    "membership_type": "test",
  },
}, false)
if err != nil {
  // handle
}
_ = resp.User
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>

<dl>
<dd>

**membership:** `*usersv1.CreateMembership`

</dd>
</dl>

<dl>
<dd>

**sendInvitationEmail:** `bool`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">UpdateMembership</a>(ctx, organizationId, userId, membership) -> (*UpdateMembershipResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates a membership for a user within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.User().UpdateMembership(ctx, "org_123", "usr_123", &users.UpdateMembership{
  Roles: []*commons.Role{{Name: "member"}},
})
if err != nil {
  // handle
}
_ = resp.User
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>

<dl>
<dd>

**membership:** `*usersv1.UpdateMembership`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">DeleteMembership</a>(ctx, organizationId, userId, cascade) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a membership for a user from an organization.

If `cascade` is true, the API may also delete related resources (behavior depends on backend).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.User().DeleteMembership(ctx, "org_123", "usr_123", false); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>

<dl>
<dd>

**cascade:** `bool`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.User().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/users.go">ResendInvite</a>(ctx, organizationId, userId) -> (*usersv1.ResendInviteResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resends a pending invite for a user in an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.User().ResendInvite(ctx, "org_123", "usr_123")
if err != nil {
  // handle
}
_ = resp.Invite
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Domains

<details><summary><code>client.Domain().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/domain.go">CreateDomain</a>(ctx, organizationId, name, options?) -> (*CreateDomainResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a domain for an organization.

The SDK supports backward-compatible signatures:
- `CreateDomain(ctx, orgId, domain)` (no options)
- `CreateDomain(ctx, orgId, domain, options)` (with options)
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
// Without options (backward compatible)
created, err := client.Domain().CreateDomain(ctx, "org_123", "acme.com")
if err != nil {
  // handle
}
_ = created.Domain

// With options
created2, err := client.Domain().CreateDomain(ctx, "org_123", "acme.com", &scalekit.CreateDomainOptions{
  DomainType: scalekit.DomainTypeOrganization,
})
if err != nil {
  // handle
}
_ = created2.Domain
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**name:** `string` - Domain name (e.g. `acme.com`)

</dd>
</dl>

<dl>
<dd>

**options?:** `*CreateDomainOptions`
- `DomainType DomainType` - `DOMAIN_TYPE_UNSPECIFIED`, `ALLOWED_EMAIL_DOMAIN`, or `ORGANIZATION_DOMAIN`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Domain().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/domain.go">GetDomain</a>(ctx, id, organizationId) -> (*GetDomainResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a domain by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
domain, err := client.Domain().GetDomain(ctx, "dom_123", "org_123")
if err != nil {
  // handle
}
_ = domain.Domain
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string` - Domain ID

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Domain().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/domain.go">ListDomains</a>(ctx, organizationId, options?) -> (*ListDomainResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists domains for an organization (supports optional filtering and pagination).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
// List all domains
all, err := client.Domain().ListDomains(ctx, "org_123")
if err != nil {
  // handle
}
_ = all.Domains

// Filter by domain type
orgDomains, err := client.Domain().ListDomains(ctx, "org_123", &scalekit.ListDomainOptions{
  DomainType: scalekit.DomainTypeOrganization,
})
if err != nil {
  // handle
}
_ = orgDomains.Domains
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**options?:** `*ListDomainOptions`
- `DomainType DomainType`
- `PageSize uint32`
- `PageNumber uint32`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Domain().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/domain.go">DeleteDomain</a>(ctx, id, organizationId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a domain by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Domain().DeleteDomain(ctx, "dom_123", "org_123"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**id:** `string`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Directories

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">CreateDirectory</a>(ctx, organizationId, directory) -> (*CreateDirectoryResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a directory for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
import (
  directoriesv1 "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/directories"
)

created, err := client.Directory().CreateDirectory(ctx, "org_123", &directoriesv1.CreateDirectory{
  DirectoryType:     directoriesv1.DirectoryType_SCIM,
  DirectoryProvider: directoriesv1.DirectoryProvider_OKTA,
})
if err != nil {
  // handle
}
_ = created.Directory
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>

<dl>
<dd>

**directory:** `*directoriesv1.CreateDirectory`

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">DeleteDirectory</a>(ctx, organizationId, directoryId) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a directory by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Directory().DeleteDirectory(ctx, "org_123", "dir_456"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string` - Directory ID

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">ListDirectories</a>(ctx, organizationId) -> (*ListDirectoriesResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists directories for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
dirs, err := client.Directory().ListDirectories(ctx, "org_123")
if err != nil {
  // handle
}
_ = dirs.Directories
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">GetDirectory</a>(ctx, organizationId, directoryId) -> (*GetDirectoryResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a directory by ID within an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
dir, err := client.Directory().GetDirectory(ctx, "org_123", "dir_123")
if err != nil {
  // handle
}
_ = dir.Directory
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">GetPrimaryDirectoryByOrganizationId</a>(ctx, organizationId) -> (*GetDirectoryResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Convenience helper to return the first directory for an organization (if any).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
dir, err := client.Directory().GetPrimaryDirectoryByOrganizationId(ctx, "org_123")
if err != nil {
  // handle
}
_ = dir.Directory
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">ListDirectoryUsers</a>(ctx, organizationId, directoryId, options?) -> (*ListDirectoryUsersResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists users from a directory (paginated). Supports optional `UpdatedAfter`, group filtering, and detail inclusion.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
includeDetail := true
updatedAfter := time.Unix(1729851960, 0)

resp, err := client.Directory().ListDirectoryUsers(ctx, "org_123", "dir_123", &scalekit.ListDirectoryUsersOptions{
  PageSize:      10,
  PageToken:     "",
  IncludeDetail: &includeDetail,
  UpdatedAfter:  &updatedAfter,
})
if err != nil {
  // handle
}
_ = resp.Users
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string`

</dd>
</dl>

<dl>
<dd>

**options?:** `*ListDirectoryUsersOptions`
- `PageSize uint32`
- `PageToken string`
- `IncludeDetail *bool`
- `DirectoryGroupId *string`
- `UpdatedAfter *time.Time`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">ListDirectoryGroups</a>(ctx, organizationId, directoryId, options?) -> (*ListDirectoryGroupsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists groups from a directory (paginated).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
includeDetail := true
resp, err := client.Directory().ListDirectoryGroups(ctx, "org_123", "dir_123", &scalekit.ListDirectoryGroupsOptions{
  PageSize:      10,
  PageToken:     "",
  IncludeDetail: &includeDetail,
})
if err != nil {
  // handle
}
_ = resp.Groups
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string`

</dd>
</dl>

<dl>
<dd>

**options?:** `*ListDirectoryGroupsOptions`
- `PageSize uint32`
- `PageToken string`
- `IncludeDetail *bool`
- `UpdatedAfter *time.Time`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">EnableDirectory</a>(ctx, organizationId, directoryId) -> (*ToggleDirectoryResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Enables a directory for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Directory().EnableDirectory(ctx, "org_123", "dir_123")
if err != nil {
  // handle
}
_ = resp.Enabled
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Directory().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/directory.go">DisableDirectory</a>(ctx, organizationId, directoryId) -> (*ToggleDirectoryResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Disables a directory for an organization.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Directory().DisableDirectory(ctx, "org_123", "dir_123")
if err != nil {
  // handle
}
_ = resp.Enabled
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string`

</dd>
</dl>

<dl>
<dd>

**directoryId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Sessions

<details><summary><code>client.Session().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/sessions.go">GetSession</a>(ctx, sessionId) -> (*SessionDetails, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches session details by session ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
session, err := client.Session().GetSession(ctx, "ses_123")
if err != nil {
  // handle
}
_ = session
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**sessionId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Session().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/sessions.go">GetUserSessions</a>(ctx, userId, pageSize, pageToken, filter?) -> (*UserSessionDetails, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists session details for a user (paginated).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Session().GetUserSessions(ctx, "usr_123", 10, "", nil)
if err != nil {
  // handle
}
_ = resp.Sessions
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>

<dl>
<dd>

**pageSize:** `uint32`

</dd>
</dl>

<dl>
<dd>

**pageToken:** `string`

</dd>
</dl>

<dl>
<dd>

**filter?:** `*sessionsv1.UserSessionFilter`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Session().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/sessions.go">RevokeSession</a>(ctx, sessionId) -> (*RevokeSessionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes a specific session by session ID.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Session().RevokeSession(ctx, "ses_123")
if err != nil {
  // handle
}
_ = resp
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**sessionId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Session().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/sessions.go">RevokeAllUserSessions</a>(ctx, userId) -> (*RevokeAllUserSessionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Revokes all sessions for a user.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Session().RevokeAllUserSessions(ctx, "usr_123")
if err != nil {
  // handle
}
_ = resp
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## API Tokens

<details><summary><code>client.Token().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/token.go">CreateToken</a>(ctx, organizationId, options) -> (*CreateTokenResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new API token for an organization with optional custom claims and expiration.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
expiry := time.Now().Add(24 * time.Hour)
resp, err := client.Token().CreateToken(ctx, "org_123", scalekit.CreateTokenOptions{
  UserId:       "usr_123",
  Description:  "Service account token",
  CustomClaims: map[string]string{
    "source": "service",
  },
  Expiry:       &expiry,
})
if err != nil {
  // handle
}
_ = resp.Token
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID to create token for

</dd>
</dl>

<dl>
<dd>

**options:** `CreateTokenOptions`
- `UserId string` - Optional: user ID to associate with token
- `CustomClaims map[string]string` - Optional: custom claims to embed in token
- `Expiry *time.Time` - Optional: token expiration time
- `Description string` - Optional: token description

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Token().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/token.go">ValidateToken</a>(ctx, token) -> (*ValidateTokenResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Validates an API token and returns token information if valid.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Token().ValidateToken(ctx, "api_token_here")
if err != nil {
  // token is invalid or expired
}
_ = resp.Token
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**token:** `string` - API token to validate

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Token().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/token.go">InvalidateToken</a>(ctx, token) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Invalidates (revokes) an API token immediately.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
if err := client.Token().InvalidateToken(ctx, "api_token_here"); err != nil {
  // handle
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**token:** `string` - API token to invalidate

</dd>
</dl>
</dd>
</dl>
</details>

<details><summary><code>client.Token().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/token.go">ListTokens</a>(ctx, organizationId, options) -> (*ListTokensResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists API tokens for an organization with optional filtering and pagination.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
// List all tokens
tokens, err := client.Token().ListTokens(ctx, "org_123", scalekit.ListTokensOptions{})
if err != nil {
  // handle
}
for _, token := range tokens.Tokens {
  _ = token
}

// Filter by user ID
userTokens, err := client.Token().ListTokens(ctx, "org_123", scalekit.ListTokensOptions{
  UserId: "usr_123",
})
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**organizationId:** `string` - Organization ID to list tokens for

</dd>
</dl>

<dl>
<dd>

**options:** `ListTokensOptions`
- `UserId string` - Optional: filter tokens by user ID
- `PageSize int32` - Optional: number of results per page
- `PageToken string` - Optional: pagination token from previous response

</dd>
</dl>
</dd>
</dl>
</details>

## Roles

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">CreateRole</a>(ctx, role) -> (*CreateRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new environment-level role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**role:** `*rolesv1.CreateRole`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">GetRole</a>(ctx, roleName) -> (*GetRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an environment-level role by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">ListRoles</a>(ctx) -> (*ListRolesResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists all environment-level roles.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">UpdateRole</a>(ctx, roleName, role) -> (*UpdateRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an environment-level role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**role:** `*rolesv1.UpdateRole`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">DeleteRole</a>(ctx, roleName, reassignRoleName?) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an environment-level role. Optionally provide `reassignRoleName` to reassign users.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**reassignRoleName?:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">GetRoleUsersCount</a>(ctx, roleName) -> (*GetRoleUsersCountResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gets the count of users associated with an environment-level role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">CreateOrganizationRole</a>(ctx, orgId, role) -> (*CreateOrganizationRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates an organization-level role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**role:** `*rolesv1.CreateOrganizationRole`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">GetOrganizationRole</a>(ctx, orgId, roleName) -> (*GetOrganizationRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches an organization-level role by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">ListOrganizationRoles</a>(ctx, orgId) -> (*ListOrganizationRolesResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists organization-level roles.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">UpdateOrganizationRole</a>(ctx, orgId, roleName, role) -> (*UpdateOrganizationRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an organization-level role by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**role:** `*rolesv1.UpdateRole`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">DeleteOrganizationRole</a>(ctx, orgId, roleName, reassignRoleName?) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes an organization-level role by name. Optionally provide `reassignRoleName`.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**reassignRoleName?:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">GetOrganizationRoleUsersCount</a>(ctx, orgId, roleName) -> (*GetOrganizationRoleUsersCountResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Gets the count of users associated with an organization-level role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">UpdateDefaultOrganizationRoles</a>(ctx, orgId, defaultMemberRole) -> (*UpdateDefaultOrganizationRolesResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the default member role for an organization.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**defaultMemberRole:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Role().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/role.go">DeleteOrganizationRoleBase</a>(ctx, orgId, roleName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes the base relationship for an organization role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**orgId:** `string`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Permissions

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">CreatePermission</a>(ctx, permission) -> (*CreatePermissionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Creates a new permission.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**permission:** `*rolesv1.CreatePermission`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">GetPermission</a>(ctx, permissionName) -> (*GetPermissionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Fetches a permission by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**permissionName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">ListPermissions</a>(ctx, pageToken?) -> (*ListPermissionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists permissions with optional pagination.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**pageToken?:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">UpdatePermission</a>(ctx, permissionName, permission) -> (*UpdatePermissionResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates an existing permission by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**permissionName:** `string`

</dd>
</dl>

<dl>
<dd>

**permission:** `*rolesv1.CreatePermission`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">DeletePermission</a>(ctx, permissionName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a permission by name.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**permissionName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">ListRolePermissions</a>(ctx, roleName) -> (*ListRolePermissionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists permissions associated with a role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">AddPermissionsToRole</a>(ctx, roleName, permissionNames) -> (*AddPermissionsToRoleResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Adds permissions to a role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**permissionNames:** `[]string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">RemovePermissionFromRole</a>(ctx, roleName, permissionName) -> error</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Removes a permission from a role.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>

<dl>
<dd>

**permissionName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Permission().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/permission.go">ListEffectiveRolePermissions</a>(ctx, roleName) -> (*ListEffectiveRolePermissionsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists effective permissions for a role (including inherited permissions).
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**roleName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Passwordless

<details><summary><code>client.Passwordless().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/passwordless.go">SendPasswordlessEmail</a>(ctx, email, options?) -> (*SendPasswordlessResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Sends a passwordless authentication email (OTP, magic link, etc. depending on configuration).
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
template := scalekit.TemplateTypeSignin
resp, err := client.Passwordless().SendPasswordlessEmail(ctx, "user@example.com", &scalekit.SendPasswordlessOptions{
  Template:         &template,
  MagiclinkAuthUri: "https://myapp.com/auth/callback",
  State:            "state",
  ExpiresIn:        1800,
  TemplateVariables: map[string]string{
    "app_name": "My App",
  },
})
if err != nil {
  // handle
}
_ = resp.AuthRequestId
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**email:** `string`

</dd>
</dl>

<dl>
<dd>

**options?:** `*SendPasswordlessOptions`
- `Template *TemplateType` (`SIGNIN`, `SIGNUP`)
- `MagiclinkAuthUri string`
- `State string`
- `ExpiresIn uint32`
- `TemplateVariables map[string]string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Passwordless().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/passwordless.go">VerifyPasswordlessEmail</a>(ctx, options) -> (*VerifyPasswordLessResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Verifies a passwordless authentication attempt using an OTP code or link token.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
verified, err := client.Passwordless().VerifyPasswordlessEmail(ctx, &scalekit.VerifyPasswordlessOptions{
  Code:          "123456",
  AuthRequestId: "auth_req_123",
})
if err != nil {
  // handle
}
_ = verified
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**options:** `*VerifyPasswordlessOptions`
- `Code string` - OTP code
- `LinkToken string` - Magic link token
- `AuthRequestId string` - Required in some flows

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.Passwordless().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/passwordless.go">ResendPasswordlessEmail</a>(ctx, authRequestId) -> (*SendPasswordlessResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Resends a passwordless authentication email for an existing auth request.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Passwordless().ResendPasswordlessEmail(ctx, "auth_req_123")
if err != nil {
  // handle
}
_ = resp.AuthRequestId
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**authRequestId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## WebAuthn

<details><summary><code>client.WebAuthn().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/webauthn.go">ListCredentials</a>(ctx, userId) -> (*ListCredentialsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists passkey credentials for a user. If `userId` is empty, the API may list credentials for the current authenticated user.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**userId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.WebAuthn().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/webauthn.go">UpdateCredential</a>(ctx, credentialId, displayName) -> (*UpdateCredentialResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates the display name of a passkey credential.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**credentialId:** `string`

</dd>
</dl>

<dl>
<dd>

**displayName:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

<details><summary><code>client.WebAuthn().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/webauthn.go">DeleteCredential</a>(ctx, credentialId) -> (*DeleteCredentialResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Deletes a passkey credential by credential ID.
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**credentialId:** `string`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Auth

<details><summary><code>client.Auth().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/auth_service.go">UpdateLoginUserDetails</a>(ctx, req) -> (*UpdateLoginUserDetailsResponse, error)</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Updates login user details associated with an authentication flow.

This method uses the Auth gRPC surface and expects a fully populated request.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
req := &scalekit.UpdateLoginUserDetailsRequest{
  ConnectionId:   "conn_123",
  LoginRequestId: "login_req_123",
  User: &scalekit.LoggedInUserDetails{
    Sub:   "sub",
    Email: "user@example.com",
  },
}

resp, err := client.Auth().UpdateLoginUserDetails(ctx, req)
if err != nil {
  // handle
}
_ = resp.GetAuthRequestId()
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**req:** `*UpdateLoginUserDetailsRequest`

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>

## Events

<details><summary><code>client.Events().<a href="https://github.com/scalekit-inc/scalekit-sdk-go/blob/main/events.go">ListEventsPaginated</a>(ctx, options) -> (*ListEventsPaginatedResponse, error)</code></summary>
<dl>
<dd>

### 📝 Description

<dl>
<dd>

<dl>
<dd>

Lists events for the environment with cursor-based pagination and optional filtering.
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
resp, err := client.Events().ListEventsPaginated(ctx, scalekit.ListEventsOptions{
  PageSize: 10,
})
if err != nil {
  // handle
}
for _, event := range resp.GetEvents() {
  _ = event
}
_ = resp.GetNextPageToken()
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ctx:** `context.Context`

</dd>
</dl>

<dl>
<dd>

**options:** `ListEventsOptions`
- `Filter *EventFilter` - Optional: filters (event types, time range, organization, source, etc.) applied to the query
- `PageSize int` - Optional: maximum number of events to return per page
- `PageToken string` - Optional: cursor from a previous call used to fetch the next page

</dd>
</dl>
</dd>
</dl>

</dd>
</dl>
</details>
