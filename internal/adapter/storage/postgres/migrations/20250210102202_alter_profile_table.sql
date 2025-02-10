-- +goose Up
-- +goose StatementBegin
ALTER TABLE "profile" ADD COLUMN "designation" TEXT;
ALTER TABLE "profile" ADD COLUMN "profile_pic" varchar(500);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "profile" DROP COLUMN "designation";
ALTER TABLE "profile" DROP COLUMN "profile_pic";
-- +goose StatementEnd
