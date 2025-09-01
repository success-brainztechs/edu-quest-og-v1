-- +goose Up
-- +goose StatementBegin
ALTER TYPE role_type_enum ADD VALUE IF NOT EXISTS 'ROLE_SUPPORT';
ALTER TYPE role_type_enum ADD VALUE IF NOT EXISTS 'ROLE_CUSTOMERCARE';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
