-- name: GetMovieByID :one
SELECT
    id,
    title,
    year,
    director
FROM movies
WHERE id = $1;

-- name: GetLastMovie :one
SELECT
    id,
    title,
    year,
    director
FROM movies
ORDER BY id DESC
LIMIT 1;
