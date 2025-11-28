-- +goose Up
-- +goose StatementBegin
ALTER TABLE refresh_tokens
    ADD COLUMN session_id UUID NOT NULL;
CREATE INDEX idx_refresh_tokens_session_id ON refresh_tokens(session_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_refresh_tokens_session_id;
ALTER TABLE refresh_tokens
    DROP COLUMN session_id;
-- +goose StatementEnd
