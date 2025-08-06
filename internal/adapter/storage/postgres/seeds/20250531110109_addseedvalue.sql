-- +goose Up
-- +goose StatementBegin
INSERT INTO "role" ("role_type")
VALUES ('ROLE_INSTRUCTOR'),
 ('ROLE_STUDENT'),
 ('ROLE_ADMIN');

INSERT INTO course_category (id, "name", "created_at", "updated_at", "deleted_at")
VALUES 
    (gen_random_uuid(), 'Technology', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL),
    (gen_random_uuid(), 'Medical', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL),
    (gen_random_uuid(), 'Business', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL);

INSERT INTO language ("name")
VALUES 
    ( 'Nepali'),
    ('English'),
    ('French');


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM "role" WHERE "role_type" = 'ROLE_INSTRUCTOR';
DELETE FROM "role" WHERE "role_type" = 'ROLE_STUDENT';
DELETE FROM "role" WHERE "role_type" = 'ROLE_ADMIN';

DELETE FROM course_category WHERE "name" = 'Technology';
DELETE FROM course_category WHERE "name" = 'Medical';
DELETE FROM course_category WHERE "name" = 'Business';
-- +goose StatementEnd
