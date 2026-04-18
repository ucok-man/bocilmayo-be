-- +goose Up
ALTER TABLE payment_methods
  ALTER COLUMN fee_percent TYPE real USING fee_percent::real;

-- +goose Down
ALTER TABLE payment_methods
  ALTER COLUMN fee_percent TYPE integer USING ROUND(fee_percent)::integer;
