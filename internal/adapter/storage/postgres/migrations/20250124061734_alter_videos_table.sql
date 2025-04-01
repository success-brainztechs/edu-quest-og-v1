-- +goose Up
-- +goose StatementBegin
-- Alter videos table
ALTER TABLE "videos"
  ADD COLUMN "chapter_id" UUID NOT NULL,
  ADD COLUMN "title" VARCHAR(255) NOT NULL,
  ADD CONSTRAINT fk_videos_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;

-- Alter quiz table
ALTER TABLE "quiz"
  ADD COLUMN "chapter_id" UUID NOT NULL,
  ADD COLUMN "title" VARCHAR(255) NOT NULL,
  ADD CONSTRAINT fk_quiz_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;

-- Alter pdf table
ALTER TABLE "pdf"
ADD COLUMN "chapter_id" UUID NOT NULL,
ADD COLUMN "title" VARCHAR(255) NOT NULL,
ADD CONSTRAINT fk_pdf_chapter FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert changes to videos table
ALTER TABLE "videos" 
  DROP COLUMN "chapter_id", 
  DROP COLUMN "title", 
  DROP CONSTRAINT fk_videos_chapter;

-- Revert changes to quiz table
ALTER TABLE "quiz" 
  DROP COLUMN "chapter_id", 
  DROP COLUMN "title", 
  DROP CONSTRAINT fk_quiz_chapter;

-- Revert changes to pdf table
ALTER TABLE "pdf" 
  DROP COLUMN "chapter_id", 
  DROP COLUMN "title", 
  DROP CONSTRAINT fk_pdf_chapter;
-- +goose StatementEnd
