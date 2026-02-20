package repo

import (
	"context"
	"database/sql"
	"github.com/redis/go-redis/v9"
	"time"
)

type UrlRepo struct {
	pgDB *sql.DB
	rDB  *redis.Client
}

func NewUrlRepo(pgDB *sql.DB, rdb *redis.Client) *UrlRepo {
	return &UrlRepo{
		pgDB: pgDB,
		rDB:  rdb,
	}
}

func (r *UrlRepo) getFromPostgres(code string) (string, error) {
	var original string
	query := "SELECT original_url FROM links WHERE short_url = $1"
	err := r.pgDB.QueryRow(query, code).Scan(&original)
	return original, err
}
func (r *UrlRepo) getFromCache(code string) (string, error) {
	return r.rDB.Get(context.Background(), code).Result()
}

func (r *UrlRepo) setToCache(code string, url string) {
	r.rDB.Set(context.Background(), code, url, 24*time.Hour)
}

func (r *UrlRepo) SaveUrl(original string, short string) error {
	// Предположим, 'shortCode' — это сгенерированная короткая строка
	_, err := r.pgDB.Exec("INSERT INTO links (original_url, short_url) VALUES ($1, $2)", original, short)
	if err != nil {
		return err
	}
	err = r.rDB.Set(context.Background(), short, original, 24*time.Hour).Err()
	return err
}

func (r *UrlRepo) GetUrlByCode(code string) (string, error) {
	val, err := r.getFromCache(code)
	if err == nil {
		return val, err
	}

	original, err := r.getFromPostgres(code)
	if err != nil {
		return "", nil
	}

	r.setToCache(code, original)
	return original, nil
}
