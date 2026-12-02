# Feature: create middleware authentication

## Intent

Create the required middleware to authenticate the api

## Description

A user that has called `/api/v1/sessions` endpoint has a `session_token` as a
cookie and for subsequent requests that `session_token` will be used to
authenticate the user. Now, we need to add an `authenticate` middleware to read
the `session_token` from the cookie.

## Out of scope

  - Create a require authentication middleware for protected endpoints.
  - Add a csrf middleware
  - Apply the middleware.

## Implementation details

  - Add `Vary: Cookie` header in the middleware.
  - Store the `user_id` in the context using a private context key.
  - When the cookie does not exist, continue as an anonymous user(no context
    key).
  - With an unknown or expired `session_token` clear the cookie (with Path: "/" and MaxAge: -1) and continue as
    anonymous(no context key) user.
  - On a database error retrieving the user id return a server error response.
  - before looking up in the database hash the token with SHA-256

## Tasks

  - Create a sqlc query in `queries/sessions.sql` to retrieve the user id by the `session_token`.
  - The query should filter expired token sessions.
  - After create the sqlc query generate the go code with `sqlc generate`.
  - Create the new middleware in a new file `middleware.go` on the root, call the
  middleware `authenticate`. 

## Verification

  - Create a test to verify the happy path.
