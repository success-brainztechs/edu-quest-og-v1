-- +goose Up
-- +goose StatementBegin
ALTER TABLE "profile"
DROP COLUMN "DOB",
ADD COLUMN "bio" VARCHAR(500);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "profile"
ADD COLUMN "DOB" DATE,
DROP COLUMN "bio";
-- +goose StatementEnd
