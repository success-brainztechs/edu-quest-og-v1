-- +goose Up
-- +goose StatementBegin
ALTER TABLE session_bookings
ADD COLUMN updated_by uuid REFERENCES users(id) ON DELETE CASCADE,
ADD COLUMN meet_link text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE session_bookings
DROP COLUMN updated_by,
Drop comlumn meet_link;
-- +goose StatementEnd
