-- +goose Up
-- +goose StatementBegin
CREATE TABLE withdrawal_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instructor_profile_id UUID NOT NULL,
   
    gross_amount NUMERIC(12,2) NOT NULL CHECK (gross_amount > 0),
    platform_fee NUMERIC(12,2) NOT NULL DEFAULT 0,
    tax_withholding NUMERIC(12,2) NOT NULL DEFAULT 0,
    processing_fee NUMERIC(12,2) NOT NULL DEFAULT 0,
    net_amount NUMERIC(12,2) NOT NULL DEFAULT 0,

    payment_method VARCHAR(50) NOT NULL,
    notes TEXT,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    requested_at TIMESTAMP NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMP,
    settled_at TIMESTAMP,
    processed_by UUID,
    
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,

    CONSTRAINT fk_withdrawal_requests_instructor_profile
        FOREIGN KEY (instructor_profile_id)
        REFERENCES instructor_profile(id)
        ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS withdrawal_requests;
-- +goose StatementEnd
