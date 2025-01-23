-- +goose Up
-- +goose StatementBegin
-- Create the ENUM type if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'course_status') THEN
        CREATE TYPE course_status AS ENUM ('draft', 'published', 'archived');
    END IF;
END $$;

-- Add the "status" column to the "chapters" table
ALTER TABLE "courses"
ADD COLUMN "status" chapter_status NOT NULL DEFAULT 'draft';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop the "status" column from the "chapters" table
ALTER TABLE "courses"
DROP COLUMN "status";

-- Drop the ENUM type if it exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'course_status') THEN
        DROP TYPE course_status;
    END IF;
END $$;
-- +goose StatementEnd
