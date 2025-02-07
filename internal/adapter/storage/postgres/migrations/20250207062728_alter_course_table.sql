-- +goose Up
-- +goose StatementBegin
CREATE TABLE "ratings" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "course_id" UUID NOT NULL REFERENCES "courses"("id") ON DELETE CASCADE,
    "user_id" UUID NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "rating" INTEGER CHECK ("rating" >= 1 AND "rating" <= 5),
    "created_at" TIMESTAMP DEFAULT NOW(),
    "updated_at" TIMESTAMP DEFAULT NOW()
);

-- Alter the "courses" table to add "price" and "rating_id"
ALTER TABLE "courses" 
ADD COLUMN "price" TEXT,
ADD COLUMN "rating_id" UUID REFERENCES "ratings"("id") ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "courses" 
DROP COLUMN IF EXISTS "price",
DROP COLUMN IF EXISTS "rating_id";

DROP TABLE IF EXISTS "ratings";
-- +goose StatementEnd
