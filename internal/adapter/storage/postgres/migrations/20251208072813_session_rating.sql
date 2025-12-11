-- +goose Up
-- +goose StatementBegin
CREATE TABLE session_rating (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    session_id UUID NOT NULL,
    tutor_id UUID NOT NULL,
    rating_token UUID,
    session_quality FLOAT CHECK (session_quality BETWEEN 0 AND 5),
    tutor_preparation FLOAT CHECK (tutor_preparation BETWEEN 0 AND 5),
    communication FLOAT CHECK (communication BETWEEN 0 AND 5),
    helpfulness FLOAT CHECK (helpfulness BETWEEN 0 AND 5),
    time_management FLOAT CHECK (time_management BETWEEN 0 AND 5),
    overall FLOAT CHECK (overall BETWEEN 0 AND 5),
    session_comment TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE session_rating;

-- +goose StatementEnd
