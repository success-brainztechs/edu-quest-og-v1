-- +goose Up
-- +goose StatementBegin
ALTER TABLE instructor_profile
ADD COLUMN  instructor_rating FLOAT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE instructor_profile
Drop COLUMN instructor_rating,
-- +goose StatementEnd
