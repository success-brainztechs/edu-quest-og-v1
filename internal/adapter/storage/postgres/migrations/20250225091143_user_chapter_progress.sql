-- +goose Up
-- +goose StatementBegin
CREATE TABLE "user_chapter_progress" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "user_id" uuid,
  "chapter_id" uuid,
  "course_id" uuid,
  "is_completed" boolean DEFAULT false,
  "completed_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT NOW(),
  "updated_at" timestamptz NOT NULL DEFAULT NOW(),

   CONSTRAINT "unique_user_chapter_course" UNIQUE ("user_id","chapter_id", "course_id"),

  -- Foreign key constraints
  CONSTRAINT "fk_course" FOREIGN KEY ("course_id") REFERENCES "courses"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_user" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_chapters" FOREIGN KEY ("chapter_id") REFERENCES "chapters"("id") ON DELETE CASCADE



);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "user_chapter_progress";
-- +goose StatementEnd
