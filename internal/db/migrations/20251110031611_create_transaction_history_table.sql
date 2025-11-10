-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';

CREATE TABLE transaction_history (
  id SERIAL PRIMARY KEY,
  transaction_id INT NOT NULL REFERENCES transactions(id),
  account_id INT NOT NULL REFERENCES accounts(id),
  amount NUMERIC(24, 10) NOT NULL,
  balance_after NUMERIC(24, 10) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE IF EXISTS transaction_history;
-- +goose StatementEnd
