-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses
ADD COLUMN  about_the_course TEXT[] DEFAULT '{}',
ADD COLUMN prerequisites TEXT[] DEFAULT '{}',
ADD COLUMN course_duration Text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
Drop COLUMN about_the_course,
Drop COLUMN prerequisites;
-- +goose StatementEnd
