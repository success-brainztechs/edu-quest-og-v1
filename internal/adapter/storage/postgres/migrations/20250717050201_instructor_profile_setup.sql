-- +goose Up
-- +goose StatementBegin

ALTER TABLE "profile"
  ADD COLUMN "country" VARCHAR(255),
  ADD COLUMN "date_of_birth" VARCHAR(255);

CREATE TABLE "instructor_profile" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "profile_id" UUID NOT NULL,
    "designation" VARCHAR(255),
    "years_of_experience" VARCHAR(255) NOT NULL,
    "linkedin_url" VARCHAR(255),
    "employment_status" VARCHAR(255),
    "introduction_video_url" VARCHAR(255),
    "preferred_audience_level" JSONB NOT NULL,
    "teaching_method" JSONB NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_profile_instructor FOREIGN KEY ("profile_id") REFERENCES "profile"("id") ON DELETE CASCADE
);

CREATE TABLE "language" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "name" VARCHAR(255) NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL
);

CREATE TABLE "instructor_languages" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "instructor_profile_id" UUID NOT NULL,
    "language_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_language_table FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE,
    CONSTRAINT fk_instructor_language FOREIGN KEY ("language_id") REFERENCES "language"("id") ON DELETE CASCADE
);

CREATE TABLE "instructor_course_categories" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "instructor_profile_id" UUID NOT NULL,
    "course_category_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_categories_table FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE,
    CONSTRAINT fk_instructor_course_categories FOREIGN KEY ("course_category_id") REFERENCES "course_category"("id") ON DELETE CASCADE
);

CREATE TABLE "education" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "university" VARCHAR(255) NOT NULL,
    "degree" VARCHAR(255) NOT NULL,
    "specialization" VARCHAR(255) NOT NULL,
    "from_year" INTEGER NOT NULL,
    "to_year" INTEGER,
    "is_current" BOOLEAN,
    "pdf_url" VARCHAR(255) NOT NULL,
    "instructor_profile_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_education FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE
);

CREATE TABLE "certification" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "subject_name" VARCHAR(255) NOT NULL,
    "certificate_name" VARCHAR(255) NOT NULL,
    "description" VARCHAR(255) NOT NULL,
    "issued_by" VARCHAR(255) NOT NULL,
    "from_year" INTEGER NOT NULL,
    "to_year" INTEGER,
    "is_current" BOOLEAN,
    "pdf_url" VARCHAR(255) NOT NULL,
    "instructor_profile_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_certification FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE
);

CREATE TABLE "availability" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "timezone" VARCHAR(255) NOT NULL,
    "availability_data" JSONB NOT NULL,
    "instructor_profile_id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_availability FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE
);

CREATE TABLE "pricing" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "instructor_profile_id" UUID NOT NULL,
    "hourly_base_rate" NUMERIC(10, 2) NOT NULL,
    "trial_class_rate" NUMERIC(10, 2),
    "multi_session_discount" NUMERIC(5, 2),
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    "updated_at" TIMESTAMPTZ DEFAULT NOW(),
    "deleted_at" TIMESTAMPTZ NULL,
    CONSTRAINT fk_instructor_profile_in_pricing FOREIGN KEY ("instructor_profile_id") REFERENCES "instructor_profile"("id") ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "profile"
  DROP COLUMN "country",
  DROP COLUMN "date_of_birth";
DROP TABLE IF EXISTS "pricing";
DROP TABLE IF EXISTS "availability";
DROP TABLE IF EXISTS "certification";
DROP TABLE IF EXISTS "education";
DROP TABLE IF EXISTS "instructor_course_categories";
DROP TABLE IF EXISTS "instructor_languages";
DROP TABLE IF EXISTS "language";
DROP TABLE IF EXISTS "instructor_profile";
-- +goose StatementEnd

