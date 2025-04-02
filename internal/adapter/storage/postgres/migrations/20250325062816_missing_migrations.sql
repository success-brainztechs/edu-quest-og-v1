-- +goose Up
-- +goose StatementBegin
ALTER TABLE "profile"
DROP COLUMN "dob",
ADD COLUMN "bio" VARCHAR(500);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "profile"
ADD COLUMN "dob" DATE,
DROP COLUMN "bio";
-- +goose StatementEnd
