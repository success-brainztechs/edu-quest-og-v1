-- +goose Up
-- +goose StatementBegin
ALTER TABLE instructor_profile
DROP COLUMN linkedin_url;

ALTER TABLE profile 
DROP COLUMN designation;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
