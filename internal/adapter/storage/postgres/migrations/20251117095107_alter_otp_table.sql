-- +goose Up
-- +goose StatementBegin
ALTER TABLE otp
ADD COLUMN phone_number VARCHAR(20);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
Alter Table otp 
DROP COLUMN phone_number;
-- +goose StatementEnd
