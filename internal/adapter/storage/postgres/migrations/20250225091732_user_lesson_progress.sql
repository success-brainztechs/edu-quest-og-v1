-- +goose Up
-- +goose StatementBegin
CREATE TABLE "user_lesson_progress" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "user_id" uuid,
  "lesson_id" uuid,
  "chapter_id" uuid,
  "is_completed" boolean DEFAULT false,
  "completed_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT NOW(),
  "updated_at" timestamptz NOT NULL DEFAULT NOW(),

CONSTRAINT "unique_user_lesson_chapter" UNIQUE ("user_id","lesson_id", "chapter_id"),

  -- Foreign key constraints
  CONSTRAINT "fk_lesson" FOREIGN KEY ("lesson_id") REFERENCES "lessons"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_user" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_chapters" FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE

);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "user_lesson_progress";
-- +goose StatementEnd
