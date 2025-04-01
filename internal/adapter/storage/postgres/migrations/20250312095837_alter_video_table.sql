-- +goose Up
-- +goose StatementBegin
ALTER TABLE "videos" RENAME COLUMN "url" TO "video_url";
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "videos" RENAME COLUMN "video_url" TO "url";
-- +goose StatementEnd
