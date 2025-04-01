-- +goose Up
-- +goose StatementBegin
ALTER TABLE "quiz"
    DROP COLUMN IF EXISTS "quiz_url",
    ADD COLUMN "description" VARCHAR(500) NOT NULL;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
ALTER TABLE "quiz"
    DROP COLUMN IF EXISTS "description",
    ADD COLUMN "quiz_url" VARCHAR(255) NOT NULL;
-- +goose StatementEnd

