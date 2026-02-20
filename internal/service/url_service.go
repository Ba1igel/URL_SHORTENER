package service

import (
	"fmt"
	"strings"
	"time"
)

type UrlRepo interface {
	SaveUrl(original string, short string) error
	GetUrlByCode(code string) (string, error)
}
type UrlService struct {
	repo UrlRepo
}

func NewUrlService(r UrlRepo) *UrlService {
	return &UrlService{
		repo: r,
	}
}

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func base62Encode(id int) string {
	if id == 0 {
		return "0"
	}
	result := make([]byte, 0, 11)
	for id > 0 {
		indexOfValue := id % 62
		result = append(result, alphabet[indexOfValue])
		id = id / 62
	}
	for i, j := 0, len(result)-1; i < j; {
		result[i], result[j] = result[j], result[i]
		i++
		j--
	}
	return string(result)
}
func (s *UrlService) GetUrlByCode(code string) (string, error) {
	return s.repo.GetUrlByCode(code)
}
func (s *UrlService) Shorten(url string) (string, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("invalid URL: must start with http:// or https://")
	}

	shortCode := base62Encode(int(time.Now().UnixNano() % 100000000))
	erer := s.repo.SaveUrl(url, shortCode)
	if erer != nil {
		return "", erer
	}

	return shortCode, nil
}
