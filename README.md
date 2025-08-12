# Digital Wallet API (Golang)

## Overview
curl -X GET http://localhost:8080/v1/wallets/user-123/balance \
curl -X GET http://localhost:8080/v1/transactions/tx-uuid \

A simple digital wallet API built with Go and MySQL. Supports asynchronous withdrawals, balance inquiry, transaction status, optimistic locking, idempotency, and API key authentication.

## Features
- Withdraw API (async, optimistic locking, idempotency)
- Balance Inquiry API
- Transaction Status API
- API Key authentication
- Concurrency-safe (optimistic locking)
- Unit & integration tests

## Installation

### 1. Install Go & MySQL
- Install Go: https://go.dev/doc/install
- Install MySQL: https://dev.mysql.com/downloads/mysql/

### 2. Setup Database
- Run migration script:
  ```sh
  mysql -u <user> -p < migrations/001_create_tables.sql
  ```
- This will create the `wallet` database and all required tables.

### 3. Clone & Install Dependencies
```sh
git clone <repo-url>
cd DigitalWalletApp_Go
go mod tidy
```

### 4. Configure Environment
Create a `.env` file in the project root:
```
MYSQL_DSN=root:root@tcp(127.0.0.1:3306)/wallet
API_KEY=your-api-key
```

## Usage

### 1. Run the API Server
```sh
go run cmd/wallet/main.go
```
Server runs on `localhost:8080`.

### 2. API Endpoints

#### Withdraw
- **POST** `/v1/wallets/{user_id}/withdraw`
- **Headers:**  
  `Authorization: Bearer <api-key>`  
  `Content-Type: application/json`
- **Body:**
  ```json
  {
    "amount": 10000,
    "currency": "IDR",
    "idempotency_key": "optional-uuid"
  }
  ```
- **Response:**
  ```json
  {
    "tx_id": "uuid",
    "status": "pending",
    "message": "Withdrawal request accepted"
  }
  ```

#### Balance Inquiry
- **GET** `/v1/wallets/{user_id}/balance`
- **Headers:**  
  `Authorization: Bearer <api-key>`
- **Response:**
  ```json
  {
    "user_id": "user-123",
    "balance": 90000,
    "currency": "IDR",
    "timestamp": "2025-08-13T12:34:56Z"
  }
  ```

#### Transaction Status
- **GET** `/v1/transactions/{tx_id}`
- **Headers:**  
  `Authorization: Bearer <api-key>`
- **Response:**
  ```json
  {
    "tx_id": "uuid",
    "status": "succeeded",
    "amount": 10000,
    "currency": "IDR",
    "timestamp": "2025-08-13T12:36:00Z"
  }
  ```

### 3. Example API Calls

```sh
curl -X POST http://localhost:8080/v1/wallets/user-123/withdraw \
  -H "Authorization: Bearer <api-key>" \
  -H "Content-Type: application/json" \
  -d '{"amount":10000,"currency":"IDR","idempotency_key":"uuid-key"}'

curl -X GET http://localhost:8080/v1/wallets/user-123/balance \
  -H "Authorization: Bearer <api-key>"

curl -X GET http://localhost:8080/v1/transactions/tx-uuid \
  -H "Authorization: Bearer <api-key>"
```

## Testing

- **Unit tests:**  
  ```sh
  go test ./test/unit/...
  ```
- **Integration tests:**  
  ```sh
  go test ./test/integration/...
  ```

## Assumptions
- Single currency (IDR)
- Withdrawals processed asynchronously by background worker
- Optimistic locking for concurrency safety
- Idempotency supported via `idempotency_key`
- API key required in `Authorization: Bearer <api-key>`

## How Async Processing Works
- Withdraw requests are recorded as "pending" transactions.
- A background goroutine polls for pending withdrawals and processes them (deducts balance, updates status).

## Project Structure
```
/cmd/wallet/main.go
/internal/handler/...
/internal/service/...
/internal/store/...
/internal/model/...
/internal/auth/...
/internal/config/...
/internal/logger/...
/test/unit/...
/test/integration/...
/migrations/001_create_tables.sql
README.md
```
