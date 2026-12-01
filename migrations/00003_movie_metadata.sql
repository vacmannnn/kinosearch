-- +goose Up
ALTER TABLE movies
    ADD COLUMN genre TEXT,
    ADD COLUMN duration_minutes INTEGER CHECK (duration_minutes > 0),
    ADD COLUMN wikidata_id TEXT CHECK (wikidata_id ~ '^Q[1-9][0-9]*$'),
    ADD COLUMN poster_page_url TEXT,
    ADD COLUMN ratings DOUBLE PRECISION CHECK (
        ratings BETWEEN 6 AND 9.5
        AND ratings = round(ratings::numeric, 1)::double precision
    );

-- +goose Down
ALTER TABLE movies
    DROP COLUMN ratings,
    DROP COLUMN poster_page_url,
    DROP COLUMN wikidata_id,
    DROP COLUMN duration_minutes,
    DROP COLUMN genre;
