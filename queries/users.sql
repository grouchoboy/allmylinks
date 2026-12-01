-- name: CreateUser :one
INSERT INTO
  users (email, password_hash)
VALUES
  (sqlc.arg (email), sqlc.arg (password_hash)) RETURNING id;

-- name: GetUserByEmail :one
SELECT
  id,
  email,
  password_hash,
  create_at
FROM
  users
WHERE
  email = sqlc.arg (email);
