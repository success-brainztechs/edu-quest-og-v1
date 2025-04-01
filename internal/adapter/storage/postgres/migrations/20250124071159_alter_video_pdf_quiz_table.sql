-- +goose Up
-- +goose StatementBegin
-- Alter videos table
ALTER TABLE "videos"
  DROP COLUMN "chapter_id",
  ADD COLUMN "lesson_id" UUID NOT NULL,
  ADD CONSTRAINT fk_videos_lesson FOREIGN KEY ("lesson_id") REFERENCES "lessons"("id") ON DELETE CASCADE;

-- Alter quiz table
ALTER TABLE "quiz"
  DROP COLUMN "chapter_id",
  ADD COLUMN "lesson_id" UUID NOT NULL,
  ADD CONSTRAINT fk_quiz_lesson FOREIGN KEY ("lesson_id") REFERENCES "lessons"("id") ON DELETE CASCADE;

-- Alter pdf table
ALTER TABLE "pdf"
  DROP COLUMN "chapter_id",
  ADD COLUMN "lesson_id" UUID NOT NULL,
  ADD CONSTRAINT fk_pdf_lesson FOREIGN KEY ("lesson_id") REFERENCES "lessons"("id") ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert changes to videos table
ALTER TABLE "videos"
  DROP COLUMN "lesson_id",
  ADD COLUMN "chapter_id" UUID NOT NULL,
  ADD CONSTRAINT fk_videos_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;

-- Revert changes to quiz table
ALTER TABLE "quiz"
  DROP COLUMN "lesson_id",
  ADD COLUMN "chapter_id" UUID NOT NULL,
  ADD CONSTRAINT fk_quiz_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;

-- Revert changes to pdf table
ALTER TABLE "pdf"
  DROP COLUMN "lesson_id",
  ADD COLUMN "chapter_id" UUID NOT NULL,
  ADD CONSTRAINT fk_pdf_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;
-- +goose StatementEnd
