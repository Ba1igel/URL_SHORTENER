package handler

import (
	"encoding/json"
	"net/http"
)

type UrlService interface {
	Shorten(url string) (string, error)
	GetUrlByCode(code string) (string, error)
}

type UrlHandler struct {
	service UrlService
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortenURL string `json:"short_url"`
}

func NewUrlHandler(s UrlService) *UrlHandler {
	return &UrlHandler{
		service: s,
	}
}

func (h *UrlHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
	}

	shortCode, err := h.service.Shorten(req.URL)
	if err != nil {
		http.Error(w, "Failed to shorten", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{
		ShortenURL: "http://localhost:8080/" + shortCode,
	}

	w.Header().Set("Content-Type", "Application-json")
	json.NewEncoder(w).Encode(resp)
}

func (h *UrlHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем код из пути (например, /abc -> abc)
	code := r.URL.Path[1:]
	if code == "" {
		http.Error(w, "Code is required", http.StatusBadRequest)
		return
	}

	original, err := h.service.GetUrlByCode(code)
	if err != nil || original == "" {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, original, http.StatusMovedPermanently)
}
