-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
CREATE TABLE transactions (
  id SERIAL PRIMARY KEY,
  from_account_id INT NOT NULL REFERENCES accounts(id),
  to_account_id INT NOT NULL REFERENCES accounts(id),
  amount NUMERIC(24, 10) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE IF EXISTS transactions;
-- +goose StatementEnd
