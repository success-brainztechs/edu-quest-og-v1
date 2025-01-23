-- +goose Up
-- +goose StatementBegin
CREATE TABLE "lessons" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "chapter_id" UUID NOT NULL,
    "lesson_type" VARCHAR(50) NOT NULL,
    "video_id" UUID,
    "pdf_id" UUID,
    "quiz_id" UUID,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP,
    CONSTRAINT fk_lesson_chapter FOREIGN KEY ("chapter_id") 
        REFERENCES "chapters"("id")
        ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "lessons";
-- +goose StatementEnd
