-- +goose Up
-- +goose StatementBegin
CREATE TABLE checkout_session (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_type TEXT NOT NULL,
    product_id UUID NOT NULL,
    payment_id UUID REFERENCES payments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    is_completed BOOLEAN DEFAULT FALSE
);

ALTER TABLE "payments"
ADD COLUMN "checkout_session_id" UUID,
ADD CONSTRAINT checkout_session_fk FOREIGN KEY ("checkout_session_id") REFERENCES "checkout_session"("id"),
ADD CONSTRAINT unique_checkout_session_id UNIQUE ("checkout_session_id");
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "payments"
DROP CONSTRAINT checkout_session_fk,
DROP CONSTRAINT unique_checkout_session_id,
DROP COLUMN "checkout_session_id";

DROP TABLE IF EXISTS checkout_session;
-- +goose StatementEnd
