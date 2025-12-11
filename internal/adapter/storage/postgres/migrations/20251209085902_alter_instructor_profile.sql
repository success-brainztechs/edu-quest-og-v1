-- +goose Up
-- +goose StatementBegin
ALTER TABLE instructor_profile
ADD COLUMN session_rating DOUBLE PRECISION DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE instructor_profile
DROP COLUMN session_rating;
-- +goose StatementEnd
