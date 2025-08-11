-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses
ADD COLUMN  pricing_type TEXT DEFAULT 'Free',
ADD COLUMN enrolled_student int;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
Drop COLUMN pricing_type,
Drop COLUMN enrolled_student;
-- +goose StatementEnd
