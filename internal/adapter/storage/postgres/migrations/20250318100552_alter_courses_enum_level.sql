-- +goose Up
-- +goose StatementBegin
CREATE TYPE course_level AS ENUM ('beginner', 'intermediate', 'advance');

-- Alter table to use ENUM type
ALTER TABLE courses 
ALTER COLUMN level TYPE course_level 
USING level::course_level;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses 
ALTER COLUMN level TYPE VARCHAR(50);
DROP TYPE course_level;
-- +goose StatementEnd
