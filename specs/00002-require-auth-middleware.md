# Feature: Require Authenticated User Middleware

## Intent

Create a middleware to require an authenticated user

## Description

The middleware will wrap the routes that require an authenticated user

## Implementation

  - Create a `requireAuthenticatedUser` middleware.
  - Return an `http.HandlerFunc`.
  - Add the header `Cache-Control: no-store`.
  - Check if the context has a user with `application.contextGetUserID`.
  - If there is no user in the context, return an unauthorized response. Reuse
    `errorResponse` for the moment.
  - If there is a user, continue with the next handler. 
  - Create a test case for an authenticated user and another for an anonymous(no
    user id in the context) user.

## Out of scope

  - Apply the middleware to any route
