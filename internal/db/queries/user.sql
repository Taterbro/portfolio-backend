-- name: CreateUser :one
INSERT INTO accounts (
  email
) VALUES (
  $1
)
RETURNING *;

-- name: QueryUser :one
SELECT *
FROM accounts
WHERE email = $1;