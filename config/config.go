package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_PASSWORD string
	JWT_SECRET  string
	DB_HOST     string
}

func InitConfig() (*Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("no .env file found (ok for prod):", err)
		return nil, err
	}
	return &Config{
		DB_PASSWORD: os.Getenv("PG_PASS"),
		JWT_SECRET:  os.Getenv("JWT_SECRET"),
		DB_HOST:     os.Getenv("DB_HOST"),
	}, nil
}
