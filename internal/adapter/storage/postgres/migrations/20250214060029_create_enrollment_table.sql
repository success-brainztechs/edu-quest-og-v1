-- +goose Up
-- +goose StatementBegin

CREATE TABLE "enrollments" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "course_id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    "created_at" TIMESTAMP DEFAULT NOW(),
    "updated_at" TIMESTAMP DEFAULT NOW(),
    "deleted_at" TIMESTAMP NULL,
    CONSTRAINT fk_enrollment_course FOREIGN KEY ("course_id") REFERENCES "courses"("id") ON DELETE CASCADE,
    CONSTRAINT fk_enrollment_user FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE
);



-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE "enrollments";
-- +goose StatementEnd
