-- +goose Up
-- +goose StatementBegin


CREATE TABLE "users" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "username" varchar NOT NULL UNIQUE,
    "password" varchar NOT NULL,
    "role_id" UUID NOT NULL,
    "account_locked" BOOL DEFAULT FALSE,   
    "account_expired" BOOL DEFAULT FALSE, 
    "account_verified" BOOL DEFAULT FALSE, 
    "password_expired" BOOL DEFAULT FALSE,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP NULL,
    CONSTRAINT "fk_role"
        FOREIGN KEY (role_id)
        REFERENCES role (id)
        ON DELETE CASCADE
);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "user";
-- +goose StatementEnd
