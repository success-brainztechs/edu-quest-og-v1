-- +goose Up
-- +goose StatementBegin
CREATE TABLE "courses" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "title" VARCHAR(255) NOT NULL,
    "description" TEXT NOT NULL,
    "level" VARCHAR(50) NOT NULL,
    "cover_image" VARCHAR(500) NOT NULL,
    "created_by" UUID NOT NULL,
    "category_id" UUID NOT NULL,
    "created_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    "deleted_at" TIMESTAMP NULL,
    -- Foreign key to reference the course_category table
    CONSTRAINT fk_category FOREIGN KEY ("category_id") 
        REFERENCES "course_category"("id")
        ON DELETE CASCADE,
    -- Foreign key to reference the users table
    CONSTRAINT fk_user FOREIGN KEY ("created_by") 
        REFERENCES "users"("id")
        ON DELETE CASCADE,
    -- Composite unique constraint
    CONSTRAINT composite_unique UNIQUE("title", "created_by")
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "courses";
-- +goose StatementEnd
