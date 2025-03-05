-- +goose Up
-- +goose StatementBegin
ALTER TABLE "user_course_progress"
ADD COLUMN "last_viewed_lesson_id" UUID,
ADD CONSTRAINT lesson_fk FOREIGN KEY ("last_viewed_lesson_id") REFERENCES "lessons"("id");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "user_course_progress"
DROP CONSTRAINT lesson_fk,
DROP COLUMN "last_viewed_lesson_id";
-- +goose StatementEnd
