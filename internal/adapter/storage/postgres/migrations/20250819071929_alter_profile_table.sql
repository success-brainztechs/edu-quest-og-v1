-- +goose Up
-- +goose StatementBegin
ALTER TABLE profile
ADD COLUMN address text,
ADD COLUMN website text,
ADD COLUMN linkedin text;


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE profile
Drop COLUMN address,
Drop COLUMN website,
Drop COLUMN linkedin;
-- +goose StatementEnd
