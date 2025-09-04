-- +goose Up
-- +goose StatementBegin
ALTER TABLE quiz
ADD column time_limit  text,
ADD column passing_score NUMERIC(5, 2);


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE quiz
DROP column time_limit,
DROP COLUMN passing_score;
-- +goose StatementEnd