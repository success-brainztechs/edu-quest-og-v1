-- +goose Up
-- +goose StatementBegin
ALTER TABLE instructor_profile
ADD COLUMN instructor_available_revenue FLOAT DEFAULT 0,
ADD COLUMN instructor_total_revenue FLOAT DEFAULT 0;

CREATE INDEX idx_instructor_profile_available_revenue
ON instructor_profile (instructor_available_revenue);

CREATE INDEX idx_instructor_profile_total_revenue
ON instructor_profile (instructor_total_revenue);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_instructor_profile_available_revenue;
DROP INDEX IF EXISTS idx_instructor_profile_total_revenue;

ALTER TABLE instructor_profile
DROP COLUMN IF EXISTS instructor_available_revenue,
DROP COLUMN IF EXISTS instructor_total_revenue;
-- +goose StatementEnd
