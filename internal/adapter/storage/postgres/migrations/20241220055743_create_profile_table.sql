-- +goose Up
-- +goose StatementBegin


CREATE TABLE "profile" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(), 
    "first_name" VARCHAR NOT NULL, 
    "middle_name" VARCHAR,
    "last_name" VARCHAR NOT NULL, 
    "phone_number" VARCHAR, 
    "email" VARCHAR NOT NULL UNIQUE, 
    "dob" VARCHAR,
    "user_id" UUID NOT NULL, 
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP, 
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP, 
    "deleted_at" TIMESTAMP NULL, 
    CONSTRAINT "fk_user_id" 
        FOREIGN KEY ("user_id") 
        REFERENCES "users" ("id")
        ON DELETE SET NULL
);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "profile";
-- +goose StatementEnd
