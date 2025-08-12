package handler

import (
	"encoding/json"
	"net/http"

	"DigitalWalletApp_Go/internal/service"

	"github.com/go-chi/chi/v5"
)

type WithdrawRequest struct {
	Amount         int64   `json:"amount"`
	Currency       string  `json:"currency"`
	IdempotencyKey *string `json:"idempotency_key"`
}

type WithdrawResponse struct {
	TxID    string `json:"tx_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func WithdrawHandler(w http.ResponseWriter, r *http.Request, walletSvc service.WalletService) {
	userID := chi.URLParam(r, "user_id")
	var req WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	txID, status, err := walletSvc.Withdraw(r.Context(), userID, req.Amount, req.Currency, req.IdempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp := WithdrawResponse{
		TxID:    txID,
		Status:  status,
		Message: "Withdrawal request accepted",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(resp)
}
