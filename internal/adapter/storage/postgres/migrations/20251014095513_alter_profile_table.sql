-- +goose Up
-- +goose StatementBegin
ALTER TABLE profile
    ALTER COLUMN email_verified SET DEFAULT false,
    ALTER COLUMN phone_number_verified SET DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE profile
    ALTER COLUMN email_verified DROP DEFAULT,
    ALTER COLUMN phone_number_verified DROP DEFAULT;
-- +goose StatementEnd
