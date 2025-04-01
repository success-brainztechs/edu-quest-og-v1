-- +goose Up
-- +goose StatementBegin
CREATE INDEX courses_title_trgm_idx 
ON courses USING gin(title gin_trgm_ops);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
Drop INDEX courses_title_trgm_idx;
-- +goose StatementEnd
