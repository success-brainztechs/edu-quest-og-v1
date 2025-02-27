-- +goose Up
-- +goose StatementBegin
ALTER TABLE "user_lesson_progress"
DROP CONSTRAINT "unique_user_lesson_chapter";

ALTER TABLE "user_lesson_progress"
DROP COLUMN "chapter_id";

ALTER TABLE "user_lesson_progress"
ADD COLUMN "course_id" UUID;

ALTER TABLE "user_lesson_progress"
ADD CONSTRAINT "fk_course"
FOREIGN KEY ("course_id") REFERENCES "courses"("id") ON DELETE CASCADE;

ALTER TABLE "user_lesson_progress"
ADD CONSTRAINT "unique_user_lesson_course" UNIQUE ("user_id", "lesson_id", "course_id");

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "user_lesson_progress"
DROP CONSTRAINT "unique_user_lesson_course";

ALTER TABLE "user_lesson_progress"
DROP CONSTRAINT "fk_course";

ALTER TABLE "user_lesson_progress"
DROP COLUMN "course_id";

ALTER TABLE "user_lesson_progress"
ADD COLUMN "chapter_id" UUID;

ALTER TABLE "user_lesson_progress"
ADD CONSTRAINT "fk_chapters"
FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;

ALTER TABLE "user_lesson_progress"
ADD CONSTRAINT "unique_user_lesson_chapter" UNIQUE ("user_id", "lesson_id", "chapter_id");

-- +goose StatementEnd
