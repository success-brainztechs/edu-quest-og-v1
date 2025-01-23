-- +goose Up
-- +goose StatementBegin
ALTER TABLE "chapters"
ADD COLUMN "status" chapter_status NOT NULL DEFAULT 'draft';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "chapters"
DROP COLUMN "status"
-- +goose StatementEnd
