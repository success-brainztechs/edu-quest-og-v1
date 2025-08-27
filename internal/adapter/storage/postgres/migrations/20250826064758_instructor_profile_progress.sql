-- +goose Up
-- +goose StatementBegin
CREATE TABLE "instructor_profile_progress" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "profile_id" UUID NOT NULL,
    "feature" VARCHAR(255) NOT NULL,
    "step" INT NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_profile_progress_instructor FOREIGN KEY ("profile_id") REFERENCES "profile"("id") ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "instructor_profile_progress";
-- +goose StatementEnd
