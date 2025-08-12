package service

import (
	"DigitalWalletApp_Go/internal/logger"
	"DigitalWalletApp_Go/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type WalletServiceImpl struct {
	DB *sql.DB
}

func NewWalletService(db *sql.DB) *WalletServiceImpl {
	return &WalletServiceImpl{DB: db}
}

func (s *WalletServiceImpl) Withdraw(ctx context.Context, userID string, amount int64, currency string, idempotencyKey *string) (string, string, error) {
	if amount <= 0 || currency != "IDR" {
		return "", "", errors.New("invalid amount or currency")
	}
	// Check idempotency
	if idempotencyKey != nil {
		var tx model.Transaction
		row := s.DB.QueryRowContext(ctx, "SELECT id, status FROM transactions WHERE idempotency_key = ? AND user_id = ?", *idempotencyKey, userID)
		if err := row.Scan(&tx.ID, &tx.Status); err == nil {
			return tx.ID, tx.Status, nil
		}
	}
	// Create pending transaction
	txID := uuid.New().String()
	_, err := s.DB.ExecContext(ctx, `INSERT INTO transactions (id, user_id, type, amount, currency, status, idempotency_key) VALUES (?, ?, 'withdraw', ?, 'IDR', 'pending', ?)`,
		txID, userID, amount, idempotencyKey)
	if err != nil {
		return "", "", err
	}
	return txID, "pending", nil
}

func (s *WalletServiceImpl) GetBalance(ctx context.Context, userID string) (*model.Wallet, error) {
	var w model.Wallet
	var updatedAtRaw []uint8
	row := s.DB.QueryRowContext(ctx, "SELECT user_id, balance, currency, version, updated_at FROM wallets WHERE user_id = ?", userID)
	if err := row.Scan(&w.UserID, &w.Balance, &w.Currency, &w.Version, &updatedAtRaw); err != nil {
		return nil, err
	}
	// Convert updatedAtRaw ([]uint8) to time.Time
	tstr := string(updatedAtRaw)
	parsed, err := time.Parse("2006-01-02 15:04:05", tstr)
	if err != nil {
		w.UpdatedAt = time.Time{} // fallback
	} else {
		w.UpdatedAt = parsed
	}
	return &w, nil
}

func (s *WalletServiceImpl) GetTransactionStatus(ctx context.Context, txID string) (*model.Transaction, error) {
	var tx model.Transaction
	row := s.DB.QueryRowContext(ctx, "SELECT id, user_id, type, amount, currency, status, idempotency_key, created_at, updated_at FROM transactions WHERE id = ?", txID)
	if err := row.Scan(&tx.ID, &tx.UserID, &tx.Type, &tx.Amount, &tx.Currency, &tx.Status, &tx.IdempotencyKey, &tx.CreatedAt, &tx.UpdatedAt); err != nil {
		return nil, err
	}
	return &tx, nil
}

// Async worker for processing pending withdrawals
func (s *WalletServiceImpl) StartAsyncWorker(ctx context.Context) {
	go func() {
		logger.Info("Async worker started")
		for {
			select {
			case <-ctx.Done():
				logger.Info("Async worker stopped")
				return
			default:
				rows, err := s.DB.QueryContext(ctx, "SELECT id, user_id, amount FROM transactions WHERE status = 'pending' AND type = 'withdraw'")
				if err != nil {
					logger.Error("Worker DB query error: " + err.Error())
					time.Sleep(time.Second)
					continue
				}
				for rows.Next() {
					var txID, userID string
					var amount int64
					if err := rows.Scan(&txID, &userID, &amount); err != nil {
						logger.Error("Worker row scan error: " + err.Error())
						continue
					}
					logger.Info("Processing tx " + txID + " for user " + userID)
					// Optimistic locking
					processed := false
					for i := 0; i < 10; i++ { // increase retries
						var version int64
						var balance int64
						row := s.DB.QueryRowContext(ctx, "SELECT version, balance FROM wallets WHERE user_id = ?", userID)
						if err := row.Scan(&version, &balance); err != nil {
							logger.Error("Worker wallet scan error: " + err.Error())
							continue
						}
						logger.Info("[DEBUG] Wallet before update for user " + userID + ": balance=" + fmt.Sprint(balance) + ", version=" + fmt.Sprint(version))
						if balance < amount {
							logger.Info("Insufficient balance for tx " + txID)
							s.DB.ExecContext(ctx, "UPDATE transactions SET status = 'failed', updated_at = NOW() WHERE id = ?", txID)
							processed = true
							break
						}
						res, err := s.DB.ExecContext(ctx, "UPDATE wallets SET balance = balance - ?, version = version + 1, updated_at = NOW() WHERE user_id = ? AND version = ? AND balance >= ?", amount, userID, version, amount)
						if err != nil {
							logger.Error("Worker wallet update error: " + err.Error())
							continue
						}
						// Debug: print wallet after update
						row2 := s.DB.QueryRowContext(ctx, "SELECT balance, version FROM wallets WHERE user_id = ?", userID)
						var balAfter int64
						var verAfter int64
						if err := row2.Scan(&balAfter, &verAfter); err == nil {
							logger.Info("[DEBUG] Wallet after update for user " + userID + ": balance=" + fmt.Sprint(balAfter) + ", version=" + fmt.Sprint(verAfter))
						}
						if rowsAffected, _ := res.RowsAffected(); rowsAffected == 1 {
							logger.Info("Withdraw succeeded for tx " + txID)
							s.DB.ExecContext(ctx, "UPDATE transactions SET status = 'succeeded', updated_at = NOW() WHERE id = ?", txID)
							processed = true
							break
						}
						time.Sleep(100 * time.Millisecond)
					}
					if !processed {
						logger.Error("Worker failed to process tx " + txID)
						s.DB.ExecContext(ctx, "UPDATE transactions SET status = 'failed', updated_at = NOW() WHERE id = ?", txID)
					}
				}
				rows.Close()
				time.Sleep(time.Second)
			}
		}
	}()
}
