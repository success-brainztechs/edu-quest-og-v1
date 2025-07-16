-- +goose Up
-- +goose StatementBegin
ALTER TABLE "question"
ADD COLUMN "weight" INTEGER NOT NULL DEFAULT 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "question"
DROP COLUMN "weight";
-- +goose StatementEnd
