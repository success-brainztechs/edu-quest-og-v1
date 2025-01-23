-- +goose Up
-- +goose StatementBegin
CREATE TABLE "quiz" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "quiz_url" VARCHAR(255) NOT NULL,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "pdf";
-- +goose StatementEnd
