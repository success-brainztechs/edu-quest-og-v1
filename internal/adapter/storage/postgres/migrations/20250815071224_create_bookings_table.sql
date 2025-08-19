-- +goose Up
-- +goose StatementBegin
CREATE TABLE session_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tutor_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_type TEXT NOT NULL,
    booked_date DATE NOT NULL,
    booked_times TEXT[] NOT NULL,
    special_request TEXT,
    phone_number TEXT,
    "status" VARCHAR(50) DEFAULT 'pending',
    admin_remarks TEXT,
    approved_by UUID REFERENCES users(id) ON DELETE CASCADE,
    upload_file TEXT,
    session_price FLOAT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS session_bookings;
-- +goose StatementEnd
