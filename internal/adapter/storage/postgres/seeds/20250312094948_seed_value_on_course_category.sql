-- +goose Up
-- +goose StatementBegin
INSERT INTO course_category (id, "name", "created_at", "updated_at", "deleted_at")
VALUES 
    (gen_random_uuid(), 'Technology', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL),
    (gen_random_uuid(), 'Medical', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL),
    (gen_random_uuid(), 'Business', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, NULL);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM course_category WHERE "name" = 'Technology';
DELETE FROM course_category WHERE "name" = 'Medical';
DELETE FROM course_category WHERE "name" = 'Business';
-- +goose StatementEnd
