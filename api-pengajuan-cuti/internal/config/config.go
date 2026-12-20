package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DbConn string
	DbHost string
	DbPort string
	DbName string
	DbUser string
	DbPass string
}

func (c *Config) LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Gagal load env: %v", err)
	}

	return &Config{
		DbConn: getEnv("DB_CONNECTION", "postgres"),
		DbHost: getEnv("DB_HOST", "localhost"),
		DbPort: getEnv("DB_PORT", "5432"),
		DbName: getEnv("DB_NAME", "api-pengajuan-cuti-db"),
		DbUser: getEnv("DB_USER", "postgres"),
		DbPass: getEnv("DB_PASS", ""),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}

	return fallback
}
