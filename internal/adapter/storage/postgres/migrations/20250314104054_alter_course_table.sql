-- +goose Up
-- +goose StatementBegin


ALTER TABLE "courses" ADD CONSTRAINT "composite_unique_title_created_by" UNIQUE("title", "created_by", "deleted_at");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE "courses" DROP CONSTRAINT "composite_unique_title_created_by";
-- +goose StatementEnd
