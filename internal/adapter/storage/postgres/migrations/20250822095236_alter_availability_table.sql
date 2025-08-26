-- +goose Up
-- +goose StatementBegin
ALTER TABLE availability
ADD COLUMN day text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE availability
drop COLUMN day;
-- +goose StatementEnd
