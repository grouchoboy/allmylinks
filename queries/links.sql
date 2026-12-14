-- name: ListLinksByUserID :many
SELECT
  id,
  user_id,
  url,
  created_at
FROM
  links
WHERE
  user_id = sqlc.arg (user_id)
ORDER BY
  created_at DESC,
  id DESC;
