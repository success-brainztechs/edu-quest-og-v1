-- +goose Up
-- +goose StatementBegin
ALTER TABLE "profile" RENAME COLUMN "first_name" TO "firstname";
ALTER TABLE "profile" RENAME COLUMN "middle_name" TO "middlename";
ALTER TABLE "profile" RENAME COLUMN "last_name" TO "lastname";
ALTER TABLE "profile" RENAME COLUMN "phone_number" TO "phonenumber";
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "profile" RENAME COLUMN "firstname" TO "first_name";
ALTER TABLE "profile" RENAME COLUMN "middlename" TO "middle_name";
ALTER TABLE "profile" RENAME COLUMN "lastname" TO "last_name";
ALTER TABLE "profile" RENAME COLUMN "phonenumber" TO "phone_number";
-- +goose StatementEnd
