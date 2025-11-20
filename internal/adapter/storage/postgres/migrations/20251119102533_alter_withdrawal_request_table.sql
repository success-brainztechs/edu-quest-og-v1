-- +goose Up
-- +goose StatementBegin
ALTER TABLE withdrawal_requests
ADD COLUMN ref_num VARCHAR(255);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE withdrawal_requests
DROP COLUMN IF EXISTS ref_num;
-- +goose StatementEnd
