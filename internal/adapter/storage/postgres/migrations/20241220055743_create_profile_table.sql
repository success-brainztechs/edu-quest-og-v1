-- +goose Up
-- +goose StatementBegin


CREATE TABLE "profile" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(), 
    "firstname" VARCHAR NOT NULL, 
    "middlename" VARCHAR,
    "lastname" VARCHAR NOT NULL, 
    "phonenumber" VARCHAR, 
    "email" VARCHAR NOT NULL UNIQUE, 
    "DOB" varchar,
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
