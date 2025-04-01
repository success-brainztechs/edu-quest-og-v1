-- +goose Up
-- +goose StatementBegin
ALTER TABLE "lessons" ADD COLUMN "preview" BOOLEAN DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "lessons" DROP COLUMN "preview";
-- +goose StatementEnd
