-- +goose Up
-- +goose StatementBegin
ALTER TABLE pdf
    ALTER COLUMN pdf_url TYPE TEXT;

ALTER TABLE videos
    ALTER COLUMN video_url TYPE TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE pdf
    ALTER COLUMN pdf_url TYPE VARCHAR(255);

ALTER TABLE videos
    ALTER COLUMN video_url TYPE VARCHAR(255);
-- +goose StatementEnd
