-- +goose Up
-- +goose StatementBegin
ALTER TABLE "chapters" 
    DROP CONSTRAINT uq_chapter_title,
    ADD CONSTRAINT uq_chapter_title_deleted UNIQUE("course_id", "title", "deleted_at");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "chapters" 
    DROP CONSTRAINT uq_chapter_title_deleted,
    ADD CONSTRAINT uq_chapter_title UNIQUE("course_id", "title");
-- +goose StatementEnd
