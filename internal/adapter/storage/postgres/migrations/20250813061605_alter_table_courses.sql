-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses
ALTER COLUMN course_rating TYPE text
USING course_rating::text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
ALTER COLUMN course_rating TYPE double precision
USING course_rating::double precision;
-- +goose StatementEnd
