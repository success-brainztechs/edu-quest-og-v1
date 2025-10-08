-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses
    ALTER COLUMN cover_image TYPE TEXT;

ALTER TABLE profile
    ALTER COLUMN profile_pic TYPE TEXT;

ALTER TABLE certification
    ALTER COLUMN pdf_url TYPE TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
    ALTER COLUMN cover_image TYPE VARCHAR(500);

ALTER TABLE profile
    ALTER COLUMN profile_pic TYPE VARCHAR(500);

ALTER TABLE certification
    ALTER COLUMN pdf_url TYPE VARCHAR(255);
-- +goose StatementEnd
