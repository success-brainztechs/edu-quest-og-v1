-- +goose Up
-- +goose StatementBegin

  

ALTER TABLE "enrollments"
    ADD CONSTRAINT "composite_course_id_and_user_id" UNIQUE("course_id", "user_id");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "enrollments"
    DROP CONSTRAINT IF EXISTS "composite_course_id_and_user_id";
-- +goose StatementEnd
