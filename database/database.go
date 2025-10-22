package database

import (
	"database/sql"
	"fmt"
	"log"

	"minimal-wear/config"

	_ "github.com/lib/pq"
)

type DB struct {
	Connection *sql.DB
}

func NewDB(cfg *config.Config) *DB {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBSSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	return &DB{Connection: db}
}

func (db *DB) TestConnection() error {
	return db.Connection.Ping()
}

func (db *DB) Close() error {
	return db.Connection.Close()
}
