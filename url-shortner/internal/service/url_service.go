package service

import (
	"context"

	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/base62"
	"github.com/4hbab/Misc-projects-system-design/url-shortner/internal/repository"
)

type URLService struct {
	repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) Shorten(ctx context.Context, longURL string) (string, error) {
	// 1. Save long URL to DB to get the auto-incrementing ID
	id, err := s.repo.Insert(ctx, longURL)
	if err != nil {
		return "", err
	}

	// 2. Convert ID to Base62 short code
	shortCode := base62.Encode(id)

	// 3. Update the DB with the generated short code
	err = s.repo.UpdateShortCode(ctx, id, shortCode)
	if err != nil {
		return "", err
	}

	return shortCode, nil
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (string, error) {
	return s.repo.GetLongURL(ctx, shortCode)
}