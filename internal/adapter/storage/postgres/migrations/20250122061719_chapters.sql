-- +goose Up
-- +goose StatementBegin
CREATE TABLE "chapters" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "course_id" UUID NOT NULL,
    "title" VARCHAR(255) NOT NULL,
    "description" TEXT,
    "order" INT NOT NULL,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP NULL,
    CONSTRAINT fk_chapter_course FOREIGN KEY ("course_id") 
        REFERENCES "courses"("id")
        ON DELETE CASCADE,
    CONSTRAINT uq_chapter_title UNIQUE("course_id", "title")
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "chapters";
-- +goose StatementEnd
