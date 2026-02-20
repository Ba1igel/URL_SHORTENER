package db

import (
	"URL_SHORTENER/config"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

func SetupRedis() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	return rdb
}

func SetupDB(password string, host string, cfg *config.Config) (*sql.DB, error) {

	dsn := fmt.Sprintf("postgres://postgres:%s@%s:5437/shortener?sslmode=disable",
		cfg.DB_PASSWORD,
		cfg.DB_HOST,
	)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	return db, err
}
