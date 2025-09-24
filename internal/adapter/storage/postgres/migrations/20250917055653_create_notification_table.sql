-- +goose Up
-- +goose StatementBegin
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT,
    subtitle TEXT,
    channel VARCHAR(50),    -- e.g. email, sms, in-app, push
    event_type VARCHAR(50), -- e.g. enrollment, review, revenue
    category VARCHAR(50),   -- e.g. "activity", "system", "message"
    status VARCHAR(20) DEFAULT 'unread',     -- e.g. unread, read, archived
    receiver_id UUID,
    receiver JSONB,         -- snapshot of receiver data
    target JSONB,           -- course/review/etc
    metadata JSONB,
    sender JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_notifications_receiver_id ON notifications(receiver_id);
CREATE INDEX idx_notifications_status ON notifications(status);
CREATE INDEX idx_notifications_event_type ON notifications(event_type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_notifications_event_type;
DROP INDEX IF EXISTS idx_notifications_status;
DROP INDEX IF EXISTS idx_notifications_receiver_id;
DROP TABLE IF EXISTS notifications;
-- +goose StatementEnd
