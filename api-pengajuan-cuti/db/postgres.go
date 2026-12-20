package db

import (
	"database/sql"
	"fmt"
	"log"
	"pengajuan-cuti/internal/config"
)

func Connect(cfg *config.Config) *sql.DB {
	dsn := fmt.Sprintf("%s://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DbConn,
		cfg.DbUser,
		cfg.DbPass,
		cfg.DbHost,
		cfg.DbPort,
		cfg.DbName,
	)	

	if dsn == "" {
		log.Fatal("Database URL tidak valid")
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatalf("Gagal membuka koneksi database: %v", err)
	}

	return db
}