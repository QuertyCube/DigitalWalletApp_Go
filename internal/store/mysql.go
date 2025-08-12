package store

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

func NewMySQL(dbURL string) (*sql.DB, error) {
	return sql.Open("mysql", dbURL)
}
