-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS ratings CASCADE;;

CREATE TABLE ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    course_id UUID NOT NULL,
    rating_token UUID ,
    clarity INTEGER ,
    teaching_style INTEGER ,
    engagement INTEGER,
    usefulness INTEGER  ,
    value_for_money INTEGER ,
    overall INTEGER ,
    comment TEXT,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_course FOREIGN KEY (course_id) REFERENCES courses(id),
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
Drop table "ratings";
-- +goose StatementEnd
