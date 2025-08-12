package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"DigitalWalletApp_Go/internal/service"
)

type BalanceResponse struct {
	UserID    string `json:"user_id"`
	Balance   int64  `json:"balance"`
	Currency  string `json:"currency"`
	Timestamp string `json:"timestamp"`
}

func BalanceHandler(w http.ResponseWriter, r *http.Request, walletSvc service.WalletService) {
	userID := chi.URLParam(r, "user_id")
	wallet, err := walletSvc.GetBalance(r.Context(), userID)
	if err != nil {
		http.Error(w, "wallet not found", http.StatusNotFound)
		return
	}
	resp := BalanceResponse{
		UserID:    wallet.UserID,
		Balance:   wallet.Balance,
		Currency:  wallet.Currency,
		Timestamp: wallet.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
