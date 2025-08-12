package config

import (
	"os"

	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func GetEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func GetMySQLDSN() string {
	return GetEnv("MYSQL_DSN", "root:rootroot@tcp(127.0.0.1:3306)/wallet")
}
