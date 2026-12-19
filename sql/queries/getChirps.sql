-- name: GetAllChirps :many
SELECT *
FROM chirps
ORDER BY created_at;

-- name: GetChirpByID :one
SELECT *
FROM chirps
WHERE id = $1;

-- name: GetChirpsByUser :many
SELECT *
FROM chirps
WHERE user_id = $1
ORDER BY created_at ASC;