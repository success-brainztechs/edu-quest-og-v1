-- +goose Up
-- +goose StatementBegin
create table site_params (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parameter_name VARCHAR(255) NOT NULL,
    parameter_value VARCHAR(255) NOT NULL
);
INSERT INTO site_params (parameter_name, parameter_value)
VALUES
  ('platform_fee', '0.05'),
  ('tax_withholding_fee', '0.08'),
  ('processing_fee', '0.025');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
Drop TABLE IF EXISTS "site_params";
-- +goose StatementEnd
