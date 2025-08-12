package main

import (
	"context"
	"net/http"

	"DigitalWalletApp_Go/internal/auth"
	"DigitalWalletApp_Go/internal/config"
	"DigitalWalletApp_Go/internal/handler"
	"DigitalWalletApp_Go/internal/logger"
	"DigitalWalletApp_Go/internal/service"

	"database/sql"

	"github.com/go-chi/chi/v5"
)

func main() {
	db, err := sql.Open("mysql", config.GetMySQLDSN())
	if err != nil {
		logger.Error("DB connection failed: " + err.Error())
		return
	}
	walletSvc := service.NewWalletService(db)
	walletSvc.StartAsyncWorker(context.Background())

	r := chi.NewRouter()
	r.Use(auth.APIKeyMiddleware)

	r.Post("/v1/wallets/{user_id}/withdraw", func(w http.ResponseWriter, r *http.Request) {
		handler.WithdrawHandler(w, r, walletSvc)
	})
	r.Get("/v1/wallets/{user_id}/balance", func(w http.ResponseWriter, r *http.Request) {
		handler.BalanceHandler(w, r, walletSvc)
	})
	r.Get("/v1/transactions/{tx_id}", func(w http.ResponseWriter, r *http.Request) {
		handler.TransactionStatusHandler(w, r, walletSvc)
	})

	http.ListenAndServe(":8080", r)
}
