-- +goose Up
-- +goose StatementBegin
CREATE TABLE "user_lesson_notes" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "user_id" uuid,
  "lesson_id" uuid,
  "notes" TEXT,
  CONSTRAINT "unique_lesson_notes" UNIQUE ("user_id","lesson_id"),
  CONSTRAINT "fk_lesson" FOREIGN KEY ("lesson_id") REFERENCES "lessons"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_user" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE

);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "user_lesson_notes";
-- +goose StatementEnd
