-- +goose Up
-- +goose StatementBegin
CREATE TABLE "user_course_progress" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "user_id" uuid NOT NULL,
  "course_id" uuid NOT NULL,
  "progress_percentage" decimal(5,2) DEFAULT 0,
  "is_completed" boolean DEFAULT false,
  "completed_at" timestamptz,
  "last_accessed_at" timestamptz DEFAULT NOW(),
  "created_at" timestamptz NOT NULL DEFAULT NOW(),
  "updated_at" timestamptz NOT NULL DEFAULT NOW(),
  
  -- Unique constraint to prevent duplicate user_course for the same user and course
  CONSTRAINT "unique_user_progress" UNIQUE ("user_id", "course_id"),

  -- Foreign key constraints
  CONSTRAINT "fk_course" FOREIGN KEY ("course_id") REFERENCES "courses"("id") ON DELETE CASCADE,
  CONSTRAINT "fk_user" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
Drop table "user_course_progress" ;
-- +goose StatementEnd
