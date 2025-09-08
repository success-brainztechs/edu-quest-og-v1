-- +goose Up
-- +goose StatementBegin
ALTER TABLE courses ALTER COLUMN status DROP DEFAULT;

ALTER TABLE courses
    ALTER COLUMN status TYPE text
    USING status::text;




ALTER TABLE courses
    ADD COLUMN admin_remarks text;

ALTER TABLE courses ALTER COLUMN status SET DEFAULT 'draft';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE courses
    DROP COLUMN IF EXISTS admin_remarks;


ALTER TABLE courses ALTER COLUMN status DROP DEFAULT;

ALTER TABLE courses
    ALTER COLUMN status TYPE chapter_status
    USING status::chapter_status;


ALTER TABLE courses
    ALTER COLUMN status SET DEFAULT 'draft'::chapter_status;

-- +goose StatementEnd
