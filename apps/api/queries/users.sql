-- name: CreateUser :one
INSERT INTO users (username, email, password_hash)
VALUES (@username, @email, @password_hash)
RETURNING id, username, email, created_at;

-- name: GetUserByEmail :one
SELECT id, username, email, password_hash, created_at
FROM users
WHERE email = @email;

-- name: GetUserByUsername :one
SELECT id, username, email, password_hash, created_at
FROM users
WHERE username = @username;

-- name: GetUserByID :one
SELECT id, username, email, created_at
FROM users
WHERE id = @id;
