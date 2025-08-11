-- +goose Up
-- +goose StatementBegin
ALTER TABLE lessons
ADD COLUMN lesson_duration Text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE lessons
Drop COLUMN lesson_duration,
-- +goose StatementEnd
