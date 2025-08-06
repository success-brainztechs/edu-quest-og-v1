-- +goose Up
-- +goose StatementBegin
ALTER TABLE "courses"
    DROP COLUMN IF EXISTS "rating_id",
    ADD COLUMN "course_rating" FLOAT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
    DROP COLUMN IF EXISTS "course_rating",
    ADD COLUMN "rating_id" UUID;

-- +goose StatementEnd
