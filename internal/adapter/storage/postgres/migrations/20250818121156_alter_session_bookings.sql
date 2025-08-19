-- +goose Up
-- +goose StatementBegin
ALTER TABLE session_bookings
ADD COLUMN updated_by uuid REFERENCES users(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE session_bookings
DROP COLUMN updated_by;
-- +goose StatementEnd
