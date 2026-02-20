package main

import (
	"URL_SHORTENER/config"
	"URL_SHORTENER/db"
	"URL_SHORTENER/internal/handler"
	"URL_SHORTENER/internal/repo"
	"URL_SHORTENER/internal/service"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("Empty config: %s", err)
	}

	pgDB, err := db.SetupDB(cfg.DB_PASSWORD, cfg.DB_HOST, cfg)
	if err != nil {
		log.Fatalf("Error connecting to DB: %v", err)
	}
	rdb := db.SetupRedis()

	// store := storage.NewServeMux()
	// UrlHandler.RegisterRouters(mux)

	r := repo.NewUrlRepo(pgDB, rdb)
	s := service.NewUrlService(r)
	urlHandler := handler.NewUrlHandler(s)

	http.HandleFunc("/shorten", urlHandler.Shorten)
	http.HandleFunc("/", urlHandler.Redirect)

	log.Println("Starting server on localhost:8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("error starting server: %v", err)
	}
}
