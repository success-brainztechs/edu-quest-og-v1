-- +goose Up
-- +goose StatementBegin
ALTER TABLE profile
ADD COLUMN is_verified BOOLEAN DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE profile
DROP COLUMN is_verified;
-- +goose StatementEnd
