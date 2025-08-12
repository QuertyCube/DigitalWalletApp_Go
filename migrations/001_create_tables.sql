
-- Create database first
CREATE DATABASE IF NOT EXISTS wallet CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE wallet;

-- users table
CREATE TABLE IF NOT EXISTS users (
  id CHAR(36) PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  email VARCHAR(100) UNIQUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- wallets table
CREATE TABLE IF NOT EXISTS wallets (
  user_id CHAR(36) PRIMARY KEY,
  balance BIGINT NOT NULL DEFAULT 0,
  currency VARCHAR(8) NOT NULL DEFAULT 'IDR',
  version BIGINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- transactions table
CREATE TABLE IF NOT EXISTS transactions (
  id CHAR(36) PRIMARY KEY,
  user_id CHAR(36) NOT NULL,
  type ENUM('withdraw','deposit') NOT NULL,
  amount BIGINT NOT NULL,
  currency VARCHAR(8) NOT NULL,
  status ENUM('pending','succeeded','failed') NOT NULL,
  idempotency_key VARCHAR(255),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_transactions_user ON transactions(user_id);
CREATE INDEX idx_transactions_idempotency ON transactions(idempotency_key);

-- Initial test data

INSERT INTO users (id, name, email) VALUES
  ('test-user-1', 'Test User 1', 'test1@example.com'),
  ('test-user-2', 'Test User 2', 'test2@example.com'),
  ('test-user-3', 'Test User 3', 'test3@example.com'),
  ('test-user-4', 'Test User 4', 'test4@example.com'),
  ('test-user-5', 'Test User 5', 'test5@example.com'),
  ('test-user-6', 'Test User 6', 'test6@example.com')
ON DUPLICATE KEY UPDATE name=VALUES(name);

INSERT INTO wallets (user_id, balance, currency, version) VALUES
  ('test-user-1', 100000, 'IDR', 0),
  ('test-user-2', 5000, 'IDR', 0),
  ('test-user-3', 0, 'IDR', 0),
  ('test-user-4', 25000, 'IDR', 0),
  ('test-user-5', 1000000, 'IDR', 0),
  ('test-user-6', 100, 'IDR', 0)
ON DUPLICATE KEY UPDATE balance=VALUES(balance), currency=VALUES(currency), version=VALUES(version);
