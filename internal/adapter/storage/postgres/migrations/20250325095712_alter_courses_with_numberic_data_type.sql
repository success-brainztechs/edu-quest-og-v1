-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses 
ALTER COLUMN price TYPE NUMERIC(10,2) 
USING NULL::NUMERIC(10,2);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses 
ALTER COLUMN price TYPE text;
-- +goose StatementEnd
