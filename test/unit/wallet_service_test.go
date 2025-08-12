package unit

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"DigitalWalletApp_Go/internal/config"
	"DigitalWalletApp_Go/internal/service"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

func cleanupTestUser(db *sql.DB, userID string) {
	db.Exec("DELETE FROM wallets WHERE user_id = ?", userID)
	db.Exec("DELETE FROM users WHERE id = ?", userID)
}

func setupTestUserAndWallet(t *testing.T, db *sql.DB, userID string, balance int64) {
	cleanupTestUser(db, userID)
	_, err := db.Exec("INSERT INTO users (id, name, email) VALUES (?, ?, ?) ", userID, "Test User", userID+"@example.com")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO wallets (user_id, balance, currency, version) VALUES (?, ?, 'IDR', 0)", userID, balance)
	if err != nil {
		t.Fatal(err)
	}
	// Debug: print wallet after setup
	row := db.QueryRow("SELECT balance FROM wallets WHERE user_id = ?", userID)
	var bal int64
	if err := row.Scan(&bal); err == nil {
		println("Wallet setup for", userID, "balance:", bal)
	}
}

func waitForTxStatus(svc *service.WalletServiceImpl, txID string, want string, db *sql.DB) bool {
	for i := 0; i < 100; i++ { // up to 20 seconds
		tx, err := svc.GetTransactionStatus(context.Background(), txID)
		if err == nil && tx.Status == want {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	// Final DB check for debugging
	row := db.QueryRow("SELECT status FROM transactions WHERE id = ?", txID)
	var status string
	err := row.Scan(&status)
	if err == nil {
		println("Final DB status for txID", txID, "is", status)
		if status == want {
			return true
		}
	}
	return false
}

var asyncWorkerStarted bool

func startAsyncWorkerOnce(svc *service.WalletServiceImpl) {
	if !asyncWorkerStarted {
		go svc.StartAsyncWorker(context.Background())
		asyncWorkerStarted = true
		// Give worker a moment to start
		time.Sleep(100 * time.Millisecond)
	}
}

func TestWalletService_SuccessfulWithdrawal(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)
	startAsyncWorkerOnce(svc)

	userID := "test-user-success"
	setupTestUserAndWallet(t, db, userID, 100000)

	txID, status, err := svc.Withdraw(context.Background(), userID, 10000, "IDR", nil)
	t.Logf("Created txID: %s, status: %s, err: %v", txID, status, err)
	if err != nil || status != "pending" {
		t.Fatalf("withdraw failed: %v, status: %s", err, status)
	}
	if !waitForTxStatus(svc, txID, "succeeded", db) {
		t.Fatalf("withdraw not processed (txID: %s)", txID)
	}
	wallet, err := svc.GetBalance(context.Background(), userID)
	if err != nil {
		t.Fatalf("failed to get wallet after withdrawal: %v", err)
	}
	println("Wallet after withdrawal for", userID, "balance:", wallet.Balance)
	if wallet.Balance != 90000 {
		t.Fatalf("balance incorrect after withdrawal: got %d, want 90000", wallet.Balance)
	}

}

func TestWalletService_BalanceInquiryAfterWithdrawal(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)
	startAsyncWorkerOnce(svc)

	userID := "test-user-balance"
	setupTestUserAndWallet(t, db, userID, 100000)

	txID, _, err := svc.Withdraw(context.Background(), userID, 10000, "IDR", nil)
	if err != nil {
		t.Fatalf("withdraw failed: %v", err)
	}
	if !waitForTxStatus(svc, txID, "succeeded", db) {
		t.Fatalf("withdraw not processed")
	}

	wallet, err := svc.GetBalance(context.Background(), userID)
	if err != nil || wallet.Balance != 90000 {
		t.Fatalf("balance incorrect after withdrawal: %v, got %d", err, wallet.Balance)
	}
}

func TestWalletService_WithdrawInsufficientFunds(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)
	startAsyncWorkerOnce(svc)

	userID := "test-user-insufficient"
	setupTestUserAndWallet(t, db, userID, 100000)

	txID, status, err := svc.Withdraw(context.Background(), userID, 200000, "IDR", nil)
	if err != nil || status != "pending" {
		t.Fatalf("withdraw failed: %v, status: %s", err, status)
	}
	if !waitForTxStatus(svc, txID, "failed", db) {
		t.Fatalf("withdraw with insufficient funds not failed")
	}
}

func TestWalletService_WithdrawInvalidCurrency(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)

	userID := "test-user-invalid-currency"
	setupTestUserAndWallet(t, db, userID, 100000)

	_, _, err = svc.Withdraw(context.Background(), userID, 1000, "USD", nil)
	if err == nil {
		t.Fatalf("should fail for invalid currency")
	}
}

func TestWalletService_WithdrawZeroAmount(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)

	userID := "test-user-zero"
	setupTestUserAndWallet(t, db, userID, 100000)

	_, _, err = svc.Withdraw(context.Background(), userID, 0, "IDR", nil)
	if err == nil {
		t.Fatalf("should fail for zero amount")
	}
}

func TestWalletService_WithdrawNegativeAmount(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)

	userID := "test-user-negative"
	setupTestUserAndWallet(t, db, userID, 100000)

	_, _, err = svc.Withdraw(context.Background(), userID, -100, "IDR", nil)
	if err == nil {
		t.Fatalf("should fail for negative amount")
	}
}

func TestWalletService_Idempotency(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)
	startAsyncWorkerOnce(svc)

	userID := "test-user-idem"
	setupTestUserAndWallet(t, db, userID, 100000)

	idemKey := uuid.New().String()
	txID1, status1, err := svc.Withdraw(context.Background(), userID, 1000, "IDR", &idemKey)
	if err != nil || status1 != "pending" {
		t.Fatalf("idempotent withdraw failed: %v", err)
	}
	txID2, status2, err := svc.Withdraw(context.Background(), userID, 1000, "IDR", &idemKey)
	if err != nil || txID1 != txID2 || status1 != status2 {
		t.Fatalf("idempotency failed: %v", err)
	}
	if !waitForTxStatus(svc, txID1, "succeeded", db) {

	}
}

func TestWalletService_BalanceInquiryNonExistentUser(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)

	_, err = svc.GetBalance(context.Background(), "no-user")
	if err == nil {
		t.Fatalf("should fail for non-existent user")
	}
}

func TestWalletService_TransactionStatusNonExistentTx(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)

	_, err = svc.GetTransactionStatus(context.Background(), "no-tx")
	if err == nil {
		t.Fatalf("should fail for non-existent tx")
	}
}

func TestWalletService_ConcurrencyMultipleWithdrawals(t *testing.T) {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewWalletService(db)
	startAsyncWorkerOnce(svc)

	userID := "test-user-concurrency"
	setupTestUserAndWallet(t, db, userID, 5000)

	txIDs := []string{}
	for i := 0; i < 5; i++ {
		txID, status, err := svc.Withdraw(context.Background(), userID, 2000, "IDR", nil)
		if err != nil || status != "pending" {
			t.Fatalf("concurrent withdraw failed: %v", err)
		}
		txIDs = append(txIDs, txID)
	}
	time.Sleep(2 * time.Second)
	successCount := 0
	failCount := 0
	for _, txID := range txIDs {
		tx, err := svc.GetTransactionStatus(context.Background(), txID)
		if err != nil {
			t.Fatalf("tx status error: %v", err)
		}
		if tx.Status == "succeeded" {
			successCount++
		} else if tx.Status == "failed" {
			failCount++
		}
	}
	if successCount != 2 || failCount != 3 {
		t.Fatalf("concurrency test failed: succeeded=%d, failed=%d", successCount, failCount)
	}
}
