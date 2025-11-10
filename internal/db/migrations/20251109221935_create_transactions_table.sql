-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';

CREATE TYPE transaction_status AS ENUM ('pending', 'completed', 'failed');

CREATE TABLE transactions (
  id SERIAL PRIMARY KEY,
  source_account_id INT NOT NULL REFERENCES accounts(id),
  destination_account_id INT NOT NULL REFERENCES accounts(id),
  amount NUMERIC(24, 10) NOT NULL,
  status transaction_status NOT NULL DEFAULT 'pending',
  description TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT check_different_accounts CHECK (source_account_id != destination_account_id)
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE IF EXISTS transactions;
DROP TYPE IF EXISTS transaction_status;
-- +goose StatementEnd
