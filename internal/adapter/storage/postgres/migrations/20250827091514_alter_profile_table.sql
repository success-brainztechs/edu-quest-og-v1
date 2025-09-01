-- +goose Up
-- +goose StatementBegin
ALTER TABLE profile
ADD column email_verified  boolean,
ADD column phone_number_verified boolean,
Add column "status" text default 'active',
drop COLUMN is_verified ;


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE profile
DROP column email_verified  ,
DROP COLUMN phone_number_verified ,
DROP COLUMN "status",
ADD COLUMN is_verified  boolean;
-- +goose StatementEnd
