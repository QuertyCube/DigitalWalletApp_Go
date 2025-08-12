package handler

import (
	"DigitalWalletApp_Go/internal/service"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type TransactionStatusResponse struct {
	TxID      string `json:"tx_id"`
	Status    string `json:"status"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Timestamp string `json:"timestamp"`
}

func TransactionStatusHandler(w http.ResponseWriter, r *http.Request, walletSvc service.WalletService) {
	txID := chi.URLParam(r, "tx_id")
	tx, err := walletSvc.GetTransactionStatus(r.Context(), txID)
	if err != nil {
		http.Error(w, "transaction not found", http.StatusNotFound)
		return
	}
	resp := TransactionStatusResponse{
		TxID:      tx.ID,
		Status:    tx.Status,
		Amount:    tx.Amount,
		Currency:  tx.Currency,
		Timestamp: tx.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
