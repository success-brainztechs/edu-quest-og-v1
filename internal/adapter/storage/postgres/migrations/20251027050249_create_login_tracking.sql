-- +goose Up
-- +goose StatementBegin
CREATE TABLE  login_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID ,
    login_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip_address TEXT NOT NULL,
    user_agent TEXT,
    method TEXT,
    success BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX  idx_login_tracking_user_id ON login_tracking (user_id);
CREATE INDEX  idx_login_tracking_success ON login_tracking (success);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS login_tracking;
-- +goose StatementEnd
