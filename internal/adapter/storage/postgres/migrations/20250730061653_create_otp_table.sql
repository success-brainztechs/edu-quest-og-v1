-- +goose Up
-- +goose StatementBegin
CREATE TABLE "otp" (
    "id"        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    "otp"       varchar,
    "token"     uuid,
    "customer_profile_id"   uuid,
    "expires_at" timestamptz,
    "used_at"    timestamptz,
    "created_at" timestamptz,
    "updated_at" timestamptz,
    "deleted_at" timestamptz,
    CONSTRAINT "fk_user_id" FOREIGN KEY ("customer_profile_id") REFERENCES "profile"("id") ON DELETE CASCADE
);
CREATE INDEX "expires_at_index" ON "otp" ("expires_at");
CREATE INDEX "used_at_index" ON "otp" ("used_at");
CREATE INDEX "otp_token_key" ON "otp" ("token");
CREATE INDEX "otp_value_key" ON "otp" ("otp");

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "otp";
-- +goose StatementEnd
