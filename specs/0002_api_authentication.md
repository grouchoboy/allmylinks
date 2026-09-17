---
status: planning # planning | approved | done
updated: 07/09/2026
---

# Spec 0002: API Authentication & Authorization (Bearer Tokens)

## Overview

Spec 0001 introduced session-based authentication for the HTML web application
(`scs` session cookies, `authenticate` / `requireAuthentication` middleware).
This spec adds a **JSON API layer** with its own authentication (opaque bearer
tokens) and authorization (user ownership + coarse-grained scopes).

The application currently exposes **no API endpoints**. This spec defines the
API conventions and the auth/authorization infrastructure, plus the token
management endpoints needed to bootstrap it. Resource endpoints (e.g. links
CRUD) are explicitly out of scope and will build on top of this layer.

**Design principle:** HTML flows keep using session cookies (unchanged from
0001). API requests are authenticated with opaque bearer tokens. A token is
always bound to a user; every handler must scope queries to the authenticated
user — there is no cross-user access.

---

## 1. API Conventions

- **Versioning**: all endpoints live under `/api/v1/`.
- **Content type**: requests and responses are `application/json`.
- **Auth header**: `Authorization: Bearer <token>` (case-insensitive scheme).
- **Response helpers** (new, in `internal/web`):
  - `writeJSON(w, status, data)` — encodes `data`, sets `Content-Type`,
    writes status.
  - `errorJSON(w, status, code, message)` — writes the standard error shape.
- **Standard error shape**:

  ```json
  {
    "error": {
      "code": "invalid_token",
      "message": "The access token is invalid or has expired"
    }
  }
  ```

  Field-level validation errors use an additional `fields` object:

  ```json
  {
    "error": {
      "code": "validation_failed",
      "message": "The request is invalid",
      "fields": { "name": "name must not be blank" }
    }
  }
  ```

- **Status codes**: `400` bad request / validation, `401` unauthenticated,
  `403` forbidden (scope), `404` not found, `405` method not allowed, `500`
  server error. `429` reserved for future rate limiting.

---

## 2. Authentication (Bearer Tokens)

### 2.1 Token Format & Generation

- Tokens are opaque random strings: `aml_` prefix + 32 random bytes encoded
  with `base64.RawURLEncoding` (e.g. `aml_7Qx2m9...`).
- Generated with `crypto/rand`; the plaintext is shown **once** at creation
  and never stored or logged.
- Only a **SHA-256 hash** of the plaintext is persisted (hex-encoded), so a
  database leak does not expose usable tokens.

```go
func generateToken() (plaintext, hash string, err error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", "", err
    }
    plaintext = "aml_" + base64.RawURLEncoding.EncodeToString(b)
    sum := sha256.Sum256([]byte(plaintext))
    return plaintext, hex.EncodeToString(sum[:]), nil
}
```

### 2.2 `apiAuthenticate` Middleware

Runs on the API chain (before handlers). Behavior:

1. Read `Authorization` header. If absent or scheme is not `Bearer` →
   `401` with `WWW-Authenticate: Bearer` header and `code: "missing_token"`.
2. Hash the presented token, look up `api_tokens` by `token_hash` (SQL
   `WHERE token_hash = $1 AND revoked_at IS NULL`).
3. If not found → `401` `code: "invalid_token"`.
4. If `expires_at` is set and in the past → `401` `code: "token_expired"`.
5. Best-effort update `last_used_at` (failure is logged, not fatal).
6. Inject `userID`, `tokenID`, and parsed `scopes` into the request context.
7. Call the next handler.

If the token is valid but the owning user no longer exists, treat as
`invalid_token` (`401`).

### 2.3 `requireAPIAuthentication` Route Guard

Unlike the HTML `requireAuthentication` (which redirects to `/login`), the API
guard responds `401` JSON:

- Unauthenticated → `401` `code: "unauthorized"` with
  `WWW-Authenticate: Bearer`.
- Authenticated → sets `Cache-Control: no-store` and continues.

---

## 3. Authorization

### 3.1 Ownership

The fundamental rule: **every query is filtered by the authenticated user's
id**. Tokens, and any future resources, are always resolved as
`WHERE user_id = <authenticatedUserID>`. Attempts to access another user's
resource return `404` (not `403`) to avoid leaking existence.

### 3.2 Scopes

Coarse-grained scopes stored on the token as a comma-separated string:

| Scope   | Allows                                        |
|---------|-----------------------------------------------|
| `read`  | Read-only endpoints (`GET`)                   |
| `write` | Mutating endpoints (`POST`, `PUT`, `DELETE`)  |

- `write` implies `read`.
- `requireScope(scope)` middleware: if the authenticated token lacks the
  scope → `403` `code: "insufficient_scope"` with
  `WWW-Authenticate: Bearer error="insufficient_scope"`.
- Token management endpoints (list/revoke) require `read`/`write` respectively
  and are always scoped to the token's own user.

---

## 4. Database Schema

```sql
CREATE TABLE IF NOT EXISTS api_tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    scopes TEXT NOT NULL DEFAULT 'read',
    expires_at DATETIME,
    last_used_at DATETIME,
    revoked_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS api_tokens_user_idx ON api_tokens (user_id);
```

- `token_hash` is the SHA-256 hex of the plaintext token (see 2.1).
- `expires_at` NULL = never expires.
- `revoked_at` NULL = active.
- `name` is a human-readable label chosen by the owner (e.g. "CI script").

**Storage layer** (`internal/storage`): new `APITokenStorage` with:
- `Insert(userID int, name, scopes string, hash string, expiresAt *time.Time) (int, error)`
- `FindByHash(hash string) (*APIToken, error)` — active tokens only
  (`revoked_at IS NULL`), joined with the user to confirm existence.
- `ListByUser(userID int) ([]APIToken, error)`
- `Revoke(userID, tokenID int) error` — `UPDATE ... SET revoked_at = ...`
  (scoped by `user_id`).
- `TouchLastUsed(tokenID int) error` — best-effort.

Add `Tokens *APITokenStorage` to the `storage.Storage` struct.

---

## 5. Token Lifecycle & Management

Tokens are created through a public credential-exchange endpoint. No web UI
for token management in this phase; list and revoke are API-only.

### 5.1 Create — `POST /api/v1/auth`

Public endpoint (no bearer token required; sits on `apiPublic`, see §6.1).
Exchanges email + password for a new token.

Request (JSON):

```json
{
  "email": "user@example.com",
  "password": "password",
  "name": "ci-script",
  "scopes": "read,write",
  "expires_at": "2027-09-07T00:00:00Z"
}
```

- `email` / `password` required.
- `name` optional (human-readable label).
- `scopes` optional; default `read` (see §10 decision 2).
- `expires_at` optional RFC 3339; omitted = never expires.

Response `201` — the plaintext `secret` is shown **exactly once**; only the
SHA-256 hash is stored (see §2.1):

```json
{
  "token": {
    "id": 3,
    "name": "ci-script",
    "scopes": ["read", "write"],
    "expires_at": "2027-09-07T00:00:00Z",
    "created_at": "2026-09-07T10:00:00Z",
    "secret": "aml_7Qx2m9V..."
  }
}
```

Errors:

- Invalid credentials → `401` `code: "invalid_credentials"`. The response is
  identical whether the email or the password is wrong, to avoid user
  enumeration.
- Validation errors → `400` `code: "validation_failed"` with `fields`.

Each call creates a new token row (repeat logins accumulate tokens) — flagged
as open decision 5 in §10.

### 5.2 List — `GET /api/v1/tokens`

Lists the authenticated user's tokens (name, scopes, expiry, last used,
created). Requires `read` scope; the hash is never returned.

### 5.3 Revoke — `DELETE /api/v1/tokens/{id}`

Requires `write` scope, always scoped by `user_id`. Revoked tokens are
rejected immediately by `apiAuthenticate`. A `write` token can revoke any of
its own user's tokens — including the token making the request (it dies after
the request completes).

### 5.4 Expiry

Optional per-token `expires_at`; expired tokens are rejected with
`token_expired`. No automatic cleanup job in this phase (deferred, see §11).

---

## 6. Middleware & Routes

### 6.1 Route layout (`internal/web/routes.go`)

```go
// API chains. apiPublic serves endpoints reachable without a token
// (the credential exchange). No session, no CSRF: bearer tokens are not
// sent automatically by browsers, so CSRF does not apply.
apiPublic := chainMiddleware(
    app.recoverPanic,
    commonHeaders,
    app.logRequest,
)

api := chainMiddleware(apiPublic, app.apiAuthenticate)
apiProtected := chainMiddleware(api, app.requireAPIAuthentication)
apiWrite    := chainMiddleware(apiProtected, app.requireScope("write"))

mux.Handle("POST /api/v1/auth", apiPublic.then(app.APIAuth))
mux.Handle("GET /api/v1/me", apiProtected.then(app.APIMe))
mux.Handle("GET /api/v1/tokens", apiProtected.then(app.APITokenList))
mux.Handle("DELETE /api/v1/tokens/{id}", apiWrite.then(app.APITokenRevoke))
```

### 6.2 Notes on existing middleware

- **CSRF (`nosurf`)**: must **not** wrap any API chain — bearer tokens are
  immune to CSRF and adding it would break non-browser clients. `preventCSRF`
  stays on the HTML `dynamic` chain only.
- **`POST /api/v1/auth`** is the one API endpoint exempt from
  `apiAuthenticate`; it sits on `apiPublic` and performs the credential
  exchange itself.
- **`requireAuthentication`** stays HTML-only; the API guard is the new
  `requireAPIAuthentication` (JSON `401` instead of redirect).
- **`commonHeaders`** CSP header is harmless for JSON responses and is kept
  for consistency.

---

## 7. Exemplar Endpoint: `GET /api/v1/me`

Proves the pipeline end-to-end and gives clients an identity check:

```json
{
  "user": {
    "id": 1,
    "email": "user@example.com"
  }
}
```

Handlers use the context-injected user; no session access.

---

## 8. Security Considerations

- Plaintext tokens are shown once, never logged, never stored — only SHA-256
  hashes in the DB.
- `WWW-Authenticate: Bearer` on every `401`/`403` per RFC 6750.
- Token lookup is a single indexed query on `token_hash`; no user-controlled
  timing side channel.
- `POST /api/v1/auth` failure responses are identical whether the email or
  the password is wrong (`401 invalid_credentials`), so the endpoint does not
  leak which credential was bad.
- `Secure` cookies already set; production should serve HTTPS (deployed behind
  TLS — out of scope here). HTTPS is **mandatory** now that credentials are
  exchanged over the API.
- Tokens are revoked server-side and rejected immediately (`revoked_at`).
- **Top risk** — rate limiting is deferred (see §11): without it,
  `/api/v1/auth` is a password-guessing surface. Acceptable for this phase,
  but revisit before exposing the API publicly.
- `last_used_at` updates are best-effort and must never fail the request.

---

## 9. Implementation TODOs

- [ ] **Storage**:
  - [ ] Add `api_tokens` table to `database.sql` and ensure it is created on
        startup (schema init).
  - [ ] Implement `APITokenStorage` (`Insert`, `FindByHash`, `ListByUser`,
        `Revoke`, `TouchLastUsed`).
  - [ ] Add `Tokens` to `storage.Storage` and wire in `main.go`.
- [ ] **API helpers**:
  - [ ] `writeJSON` / `errorJSON` helpers in `internal/web`.
  - [ ] Standard error shape incl. `fields` for validation.
- [ ] **Middleware**:
  - [ ] `generateToken()` (crypto/rand, SHA-256 hash).
  - [ ] `apiAuthenticate` — parse header, lookup, expiry/revocation checks,
        context injection.
  - [ ] `requireAPIAuthentication` — JSON `401` guard.
  - [ ] `requireScope` — `403` guard.
- [ ] **Context**:
  - [ ] Context keys for `userID`, `tokenID`, `scopes`.
- [ ] **Handlers**:
  - [ ] `APIAuth` (`POST /api/v1/auth`) — credential exchange; returns the
        plaintext secret exactly once.
  - [ ] `APIMe` (`GET /api/v1/me`).
  - [ ] `APITokenList` (`GET /api/v1/tokens`).
  - [ ] `APITokenRevoke` (`DELETE /api/v1/tokens/{id}`).
- [ ] **Routes**: restructure `Routes()` per §6.1; keep CSRF off the API chain.
- [ ] **Verification**:
  - [ ] `POST /api/v1/auth` with valid credentials → `201`, plaintext secret
        returned once; call `GET /api/v1/me` with
        `curl -H "Authorization: Bearer aml_..."` → `200`.
  - [ ] Wrong password → `401 invalid_credentials` with a message identical
        to the unknown-email case.
  - [ ] Missing / invalid fields → `400 validation_failed` with `fields`.
  - [ ] No header / garbage token → `401` with `WWW-Authenticate`.
  - [ ] Revoked token → `401`; expired token → `401 token_expired`.
  - [ ] `write`-scoped endpoint with `read`-only token → `403`.
  - [ ] Token list/revoke only shows the authenticated user's tokens.

---

## 10. Open Decisions (for review)

**Resolved** (review note): token creation surface → `POST /api/v1/auth`
(email + password exchange), per §5.1. No web UI for token management.

1. **Scope granularity**: coarse `read`/`write` is proposed. Alternatives:
   per-resource scopes (e.g. `links:read`) or no scopes at all (token = full
   access). Recommendation: coarse scopes now, refine when resource
   endpoints exist.
2. **Default scopes on creation**: `read` default vs `read,write` default.
   Recommendation: default `read` (least privilege).
3. **Cookie auth for same-origin API calls**: should `/api/v1/*` also accept
   the session cookie (browser `fetch` without a token)? Recommendation: no —
   keep one auth mechanism per surface; browsers use the web UI, machines use
   tokens.
4. **`GET /api/v1/tokens` response shape**: include `last_used_at` and
   `expires_at`? Recommendation: yes, but never the hash.
5. **Repeat login behavior**: `POST /api/v1/auth` creates a new token on
   every call → repeated logins accumulate rows. Alternative: return an
   existing active token for the user if one matches the requested
   scopes/name. Recommendation: create a new token each call, keep it
   simple; revisit if proliferation becomes a problem.

---

## 11. Scope & Future Considerations

- **Deferred**:
  - Resource endpoints (links CRUD) — build on this layer in a future spec.
  - Rate limiting / brute-force protection on `/api/v1/auth` and token
    endpoints — **top risk** until implemented (see §8).
  - Token rotation / refresh; short-lived tokens with refresh flow.
  - Automatic cleanup of expired/revoked tokens.
  - Per-resource or fine-grained scopes.
  - API documentation (OpenAPI).
