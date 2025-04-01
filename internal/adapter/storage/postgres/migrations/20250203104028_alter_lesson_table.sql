-- +goose Up
-- +goose StatementBegin
ALTER TABLE "lessons" 
  ADD COLUMN "lesson_order" INT;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "lessons"
  DROP COLUMN "lesson_order";
-- +goose StatementEnd
