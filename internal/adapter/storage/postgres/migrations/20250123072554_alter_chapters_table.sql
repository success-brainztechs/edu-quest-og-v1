-- +goose Up
-- +goose StatementBegin
ALTER TABLE chapters RENAME COLUMN "order" TO "chapter_order";
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
