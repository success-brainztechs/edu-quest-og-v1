-- +goose Up
-- +goose StatementBegin
CREATE TABLE instructor_rating (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instructor_id UUID NOT NULL REFERENCES instructor_profile(id) ON DELETE CASCADE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rating_token UUID ,
    teaching_quality FLOAT CHECK (teaching_quality BETWEEN 1 AND 5),
    engagement FLOAT CHECK (engagement BETWEEN 1 AND 5),
    responsiveness FLOAT CHECK (responsiveness BETWEEN 1 AND 5),
    support FLOAT CHECK (support BETWEEN 1 AND 5),
    communication FLOAT CHECK (communication BETWEEN 1 AND 5),
    overall FLOAT CHECK (overall BETWEEN 1 AND 5),
    instructor_comment TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS instructor_rating;
-- +goose StatementEnd
