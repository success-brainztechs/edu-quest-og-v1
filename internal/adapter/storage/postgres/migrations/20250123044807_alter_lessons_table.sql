-- +goose Up
-- +goose StatementBegin
ALTER TABLE "lessons"
ADD CONSTRAINT fk_lesson_video FOREIGN KEY ("video_id") REFERENCES "videos" ("id") ON DELETE SET NULL;

ALTER TABLE "lessons"
ADD CONSTRAINT fk_lesson_pdf FOREIGN KEY ("pdf_id") REFERENCES "pdf" ("id") ON DELETE SET NULL;

ALTER TABLE "lessons"
ADD CONSTRAINT fk_lesson_quiz FOREIGN KEY ("quiz_id") REFERENCES "quiz" ("id") ON DELETE SET NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "lessons" DROP CONSTRAINT IF EXISTS fk_lesson_video;
ALTER TABLE "lessons" DROP CONSTRAINT IF EXISTS fk_lesson_pdf;
ALTER TABLE "lessons" DROP CONSTRAINT IF EXISTS fk_lesson_quiz;
-- +goose StatementEnd

