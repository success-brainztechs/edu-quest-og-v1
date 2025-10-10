-- +goose Up
-- +goose StatementBegin
CREATE TABLE "quiz_sessions" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "student_id" UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    "quiz_id" UUID NOT NULL REFERENCES quiz (id) ON DELETE CASCADE,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ
);

ALTER TABLE "student_answers"
ADD COLUMN session_id uuid NOT NULL REFERENCES quiz_sessions(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "quiz_sessions";

ALTER TABLE "student_answers"
DROP COLUMN session_id;
-- +goose StatementEnd
