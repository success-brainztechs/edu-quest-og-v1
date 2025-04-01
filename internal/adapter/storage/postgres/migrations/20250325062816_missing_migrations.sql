-- +goose Up
-- +goose StatementBegin
ALTER TABLE "profile"
DROP COLUMN "DOB",
ADD COLUMN "bio" VARCHAR(500);

ALTER TABLE "videos" RENAME COLUMN "url" TO "video_url";
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ADD COLUMN "DOB" DATE,
DROP COLUMN "bio";
ALTER TABLE "videos" RENAME COLUMN "video_url" TO "url";
-- +goose StatementEnd
