-- +goose Up
-- +goose StatementBegin

ALTER TABLE "student_answers"
  ADD COLUMN "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  ADD COLUMN "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  ADD COLUMN "deleted_at" TIMESTAMP NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "student_answers"
  DROP COLUMN "created_at",
  DROP COLUMN "updated_at",
  DROP COLUMN "deleted_at";
-- +goose StatementEnd
