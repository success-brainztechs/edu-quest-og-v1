-- +goose Up
-- +goose StatementBegin
ALTER TABLE videos
    ADD COLUMN upload_id   TEXT,
    ADD COLUMN asset_id    TEXT,
    ADD COLUMN playback_id TEXT,
    ADD COLUMN duration    DOUBLE PRECISION;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE videos
    DROP COLUMN IF EXISTS upload_id,
    DROP COLUMN IF EXISTS asset_id,
    DROP COLUMN IF EXISTS playback_id,
    DROP COLUMN IF EXISTS duration;
-- +goose StatementEnd
