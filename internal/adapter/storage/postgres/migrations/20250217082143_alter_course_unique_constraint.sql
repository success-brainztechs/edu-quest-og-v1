-- +goose Up
-- +goose StatementBegin
ALTER TABLE "courses"
    DROP CONSTRAINT composite_unique,
    ADD CONSTRAINT uq_course_title_deleted UNIQUE("title", "created_by", "deleted_at");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "courses"
    DROP CONSTRAINT uq_course_title_deleted,
    ADD CONSTRAINT composite_unique UNIQUE("title", "created_by");
-- +goose StatementEnd
