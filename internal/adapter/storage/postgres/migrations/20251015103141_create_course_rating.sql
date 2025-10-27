-- +goose Up
-- +goose StatementBegin
CREATE TABLE "course_rating" (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    rating_token UUID DEFAULT gen_random_uuid(),

    content_quality FLOAT CHECK (content_quality BETWEEN 1 AND 5),
    course_difficulty FLOAT CHECK (course_difficulty BETWEEN 1 AND 5),
    practical_value FLOAT CHECK (practical_value BETWEEN 1 AND 5),
    course_organization FLOAT CHECK (course_organization BETWEEN 1 AND 5),
    value_for_money FLOAT CHECK (value_for_money BETWEEN 1 AND 5),

    overall FLOAT CHECK (overall BETWEEN 1 AND 5),
    course_comment TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS course_rating;
-- +goose StatementEnd
