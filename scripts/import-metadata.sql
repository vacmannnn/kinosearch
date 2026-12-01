-- Run from the repository root with make import-metadata.
\set ON_ERROR_STOP on
\encoding UTF8
BEGIN;

CREATE TEMP TABLE metadata_import (
    id integer PRIMARY KEY,
    title text NOT NULL,
    year integer NOT NULL,
    director text NOT NULL,
    wikidata_id text,
    genre text,
    duration_minutes integer,
    poster_image_url text,
    ratings numeric NOT NULL CHECK (ratings BETWEEN 6 AND 9.5 AND ratings = round(ratings, 1))
) ON COMMIT DROP;

\copy metadata_import FROM pstdin WITH (FORMAT csv, HEADER MATCH, ENCODING 'UTF8')

LOCK TABLE movies IN SHARE ROW EXCLUSIVE MODE;

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM metadata_import) THEN
        RAISE EXCEPTION 'Empty movie catalogue';
    END IF;

    IF EXISTS (
        SELECT FROM metadata_import AS i
        FULL JOIN movies AS m ON m.id = i.id
        WHERE i.id IS NULL OR m.id IS NULL
           OR (m.title, m.year, m.director) IS DISTINCT FROM (i.title, i.year, i.director)
           OR (m.wikidata_id IS NOT NULL AND i.wikidata_id IS NOT NULL AND m.wikidata_id <> i.wikidata_id)
    ) THEN
        RAISE EXCEPTION 'Movie identities differ from the metadata snapshot';
    END IF;
END
$$;

UPDATE movies AS m
SET wikidata_id = COALESCE(i.wikidata_id, m.wikidata_id),
    genre = COALESCE(i.genre, m.genre),
    duration_minutes = COALESCE(i.duration_minutes, m.duration_minutes),
    poster_image_url = COALESCE(i.poster_image_url, m.poster_image_url),
    ratings = COALESCE(m.ratings, i.ratings)
FROM metadata_import AS i
WHERE i.id = m.id
  AND (m.ratings IS NULL
       OR (m.wikidata_id, m.genre, m.duration_minutes, m.poster_image_url) IS DISTINCT FROM
          (COALESCE(i.wikidata_id, m.wikidata_id), COALESCE(i.genre, m.genre),
           COALESCE(i.duration_minutes, m.duration_minutes), COALESCE(i.poster_image_url, m.poster_image_url)));

COMMIT;
