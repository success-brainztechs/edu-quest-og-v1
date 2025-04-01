-- +goose Up
-- +goose StatementBegin
INSERT INTO "role" ("role_type")
VALUES ('ROLE_INSTRUCTOR'),
 ('ROLE_STUDENT'),
 ('ROLE_ADMIN');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM "role" WHERE "role_type" = 'ROLE_INSTRUCTOR';
DELETE FROM "role" WHERE "role_type" = 'ROLE_STUDENT';
DELETE FROM "role" WHERE "role_type" = 'ROLE_ADMIN';

-- +goose StatementEnd
