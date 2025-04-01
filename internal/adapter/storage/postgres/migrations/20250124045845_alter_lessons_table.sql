-- +goose Up
-- +goose StatementBegin
CREATE TYPE lessn_type_enum AS ENUM ('pdf', 'video', 'quiz');

-- Alter the column to use the new ENUM type
ALTER TABLE "lessons" 
  ALTER COLUMN lesson_type TYPE lessn_type_enum
  USING lesson_type::lessn_type_enum;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "lessons"
ALTER COLUMN lesson_type TYPE TEXT;

-- Drop the ENUM type
DROP TYPE lessn_type_enum;
-- +goose StatementEnd
