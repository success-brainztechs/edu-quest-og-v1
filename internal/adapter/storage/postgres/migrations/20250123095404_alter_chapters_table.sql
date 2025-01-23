-- +goose Up
-- +goose StatementBegin
-- Create the ENUM type if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'chapter_status') THEN
        CREATE TYPE chapter_status AS ENUM ('draft', 'published', 'archived');
    END IF;
END $$;

-- Add the "status" column to the "chapters" table
ALTER TABLE "chapters"
ADD COLUMN "status" chapter_status NOT NULL DEFAULT 'draft';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop the "status" column from the "chapters" table
ALTER TABLE "chapters"
DROP COLUMN "status";

-- Drop the ENUM type if it exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'chapter_status') THEN
        DROP TYPE chapter_status;
    END IF;
END $$;
-- +goose StatementEnd
