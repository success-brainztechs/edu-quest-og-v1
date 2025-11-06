-- +goose Up
-- +goose StatementBegin
CREATE TABLE instructor_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    instructor_profile_id UUID NOT NULL,
    account_holder_name VARCHAR(255) NOT NULL,
    bank_name VARCHAR(255) NOT NULL,
    account_number VARCHAR(100) NOT NULL,
    account_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,

    CONSTRAINT fk_instructor_bank_accounts_instructor_profile
        FOREIGN KEY (instructor_profile_id)
        REFERENCES instructor_profile(id)
        ON DELETE CASCADE,
    CONSTRAINT uq_instructor_bank UNIQUE (instructor_profile_id, bank_name, account_number)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS instructor_bank_accounts;
-- +goose StatementEnd
