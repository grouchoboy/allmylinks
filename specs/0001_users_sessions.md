---
status: planning # planning | approved | done
updated: 25/08/2026
---

# Spec 0001: User Sessions and Authentication

## Overview
This specification outlines the implementation of user authentication and session management in the Go web application using SQLite, standard HTTP templates, and the `github.com/alexedwards/scs/v2` session management library.

---

## 1. Dependencies & Database Connection

- **Database Scanning**: `github.com/georgysavva/scany/v2` (`sqlscan`) for scanning database rows into Go structs with standard `database/sql`.
- **SQLite Driver**: `modernc.org/sqlite` (pure Go, CGO-free, registered driver name `"sqlite"`).
- **Session Manager**: `github.com/alexedwards/scs/v2` with `github.com/alexedwards/scs/sqlite3store` (compatible with `modernc.org/sqlite` via standard `*sql.DB`; no CGO or `mattn/go-sqlite3` required).
- **Initialization**:
  - Open a `*sql.DB` connection pool in `main.go`:
    ```go
    // file:app.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)
    func openDB(dsn string) (*sql.DB, error) {
        db, err := sql.Open("sqlite", dsn)
        if err != nil {
            return nil, err
        }
        if err = db.Ping(); err != nil {
            db.Close()
            return nil, err
        }
        return db, nil
    }
    ```
  - Initialize `scs.SessionManager`:
    - Set `sessionManager.Store = sqlite3store.New(db)`.
    - Configure lifetime (e.g. 12 hours) and cookie attributes (`HttpOnly`, `SameSite=Lax`, `Secure`).
  - Attach `DB` (`*sql.DB`) and `SessionManager` to `web.Application`.

---

## 2. Database Schema

### `users` Table
Stores registered user credentials.

```sql
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    hashed_password BLOB NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### `sessions` Table
Managed by `alexedwards/scs/sqlite3store` to persist session tokens, serialized session data, and expiration timestamps.

```sql
CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    data BLOB NOT NULL,
    expiry REAL NOT NULL
);

CREATE INDEX IF NOT EXISTS sessions_expiry_idx ON sessions(expiry);
```

### 2.1 Test User Seeding (Dev / Testing)
To enable testing without implementing a registration flow in this phase:
- On application startup (during database setup), check if the `users` table is empty (`SELECT COUNT(*) FROM users`).
- If empty, dynamically hash `password123` with `bcrypt.GenerateFromPassword` and insert the default user (`admin@example.com`).

---

## 3. User Login Flow

1. **Request**: User submits credentials via `POST /login` (`email`, `password`).
2. **Validation**: Validate required fields and formats using the existing form validator.
3. **Authentication**:
   - Query user by email from SQLite.
   - Compare submitted password with `hashed_password` using `golang.org/x/crypto/bcrypt`.
4. **Session Creation**:
   - Renew session token to prevent session fixation attacks: `sessionManager.RenewToken(r.Context())`.
   - Store user identifier in session: `sessionManager.Put(r.Context(), "authenticatedUserID", user.ID)`.
5. **Response**: Redirect user to target destination (e.g., `/`).

---

## 4. Middleware Pipeline & Authentication

- **Session Middleware (`sessionManager.LoadAndSave`)**:
  - Added to the dynamic middleware chain before CSRF and application handlers.
  - Automatically reads session cookies, loads session data from SQLite into request context, and writes updated session cookies / SQLite records on response.

- **`authenticate` Middleware**:
  - Checks if `"authenticatedUserID"` exists in session: `sessionManager.Exists(r.Context(), "authenticatedUserID")`.
  - If exists, queries user details from SQLite to verify the account is still valid.
  - Injects authenticated user information into request context (`r.Context()`).
  - Sets `IsAuthenticated` (and user info) in `TemplateData` for HTML rendering.

- **`requireAuthentication` Middleware (Route Guard)**:
  - Checks if user is authenticated in the request context.
  - If unauthenticated, redirects to `GET /login`.
  - If authenticated, calls the next handler in chain.

---

## 5. Implementation TODOs

- [ ] **Dependencies**:
  - [ ] Add `modernc.org/sqlite`
  - [ ] Add `github.com/georgysavva/scany/v2`
  - [ ] Add `github.com/alexedwards/scs/v2` and `github.com/alexedwards/scs/sqlite3store`
  - [ ] Add `golang.org/x/crypto/bcrypt`
- [ ] **Database & Models**:
  - [ ] Create SQLite connection initializer (`*sql.DB`) with WAL mode & foreign keys enabled.
  - [ ] Initialize `users` and `sessions` tables on startup.
  - [ ] Seed default test user if `users` table is empty (`admin@example.com` / `password123`).
  - [ ] Implement `UserModel` with `Authenticate(email, password)` and `Get(id)` methods using `scany/v2/sqlscan`.
- [ ] **Application & Session Setup**:
  - [ ] Initialize `scs.SessionManager` with `sqlite3store.New(db)` in `main.go`.
  - [ ] Update `web.Application` struct to hold `SessionManager` and `UserModel`.
- [ ] **Middleware & Context**:
  - [ ] Add `sessionManager.LoadAndSave` to the dynamic middleware chain.
  - [ ] Implement `authenticate` middleware to populate context and `TemplateData.IsAuthenticated`.
  - [ ] Implement `requireAuthentication` route guard middleware.
- [ ] **Handlers & Views**:
  - [ ] Update `POST /login` handler to authenticate credentials, renew session token, and store `authenticatedUserID`.
  - [ ] Update `TemplateData` and base templates with authentication state.
- [ ] **Verification**:
  - [ ] Log in with seeded test user (`admin@example.com`) and verify session cookie is set.
  - [ ] Verify invalid login shows validation/auth error.
  - [ ] Verify protected routes redirect unauthenticated users to `/login`.

---

## 6. Scope & Future Considerations

- **Deferred**:
  - User logout (`POST /logout` / `sessionManager.Destroy(r.Context())`).
  - Dedicated API token support / bearer token endpoints.
  - Formal database migration tooling.
  - User registration / signup flows.
  - Password reset flows.

