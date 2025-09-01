-- +goose Up
-- +goose StatementBegin
ALTER TABLE INSTRUCTOR_PROFILE
ADD column is_verified  boolean default 'false';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE INSTRUCTOR_PROFILE
DROP column is_verified;
-- +goose StatementEnd
