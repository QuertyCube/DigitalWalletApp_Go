package service

import (
	"DigitalWalletApp_Go/internal/model"
	"context"
)

// Service interface for wallet operations
type WalletService interface {
	Withdraw(ctx context.Context, userID string, amount int64, currency string, idempotencyKey *string) (string, string, error)
	GetBalance(ctx context.Context, userID string) (*model.Wallet, error)
	GetTransactionStatus(ctx context.Context, txID string) (*model.Transaction, error)
	StartAsyncWorker(ctx context.Context)
}

// ...implementation will be added...
