-- name: GetMovieByID :one
SELECT
    id,
    title,
    year,
    director,
    genre,
    duration_minutes,
    wikidata_id,
    poster_page_url,
    ratings,
    poster_image_url
FROM movies
WHERE id = $1;

-- name: GetLastMovie :one
SELECT
    id,
    title,
    year,
    director,
    genre,
    duration_minutes,
    wikidata_id,
    poster_page_url,
    ratings,
    poster_image_url
FROM movies
ORDER BY id DESC
LIMIT 1;
