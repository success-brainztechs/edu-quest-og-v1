-- +goose Up
-- +goose StatementBegin

CREATE TYPE "role_type_enum" AS ENUM ('ROLE_INSTRUCTOR', 'ROLE_STUDENT', 'ROLE_ADMIN');

CREATE TABLE "role" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "role_type"  role_type_enum NOT NULL UNIQUE DEFAULT 'ROLE_INSTRUCTOR' ,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP NULL
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "role";
DROP TYPE IF EXISTS "role_type_enum";
-- +goose StatementEnd
