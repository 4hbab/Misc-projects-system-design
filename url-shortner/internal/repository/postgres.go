package repository

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("url not found")

type URLRepository struct {
	DB *sql.DB
}

func NewURLRepository(db *sql.DB) *URLRepository {
	return &URLRepository{DB: db}
}

// Insert generates the DB ID, which we need for Base62 encoding
func (r *URLRepository) Insert(ctx context.Context, longURL string) (uint64, error) {
	var id uint64
	query := `INSERT INTO urls (long_url) VALUES ($1) RETURNING id`
	err := r.DB.QueryRowContext(ctx, query, longURL).Scan(&id)
	return id, err
}

// UpdateShortCode saves the generated Base62 string back to the row
func (r *URLRepository) UpdateShortCode(ctx context.Context, id uint64, shortCode string) error {
	query := `UPDATE urls SET short_code = $1 WHERE id = $2`
	_, err := r.DB.ExecContext(ctx, query, shortCode, id)
	return err
}

// GetLongURL retrieves the original URL for redirection
func (r *URLRepository) GetLongURL(ctx context.Context, shortCode string) (string, error) {
	var longURL string
	query := `SELECT long_url FROM urls WHERE short_code = $1`
	err := r.DB.QueryRowContext(ctx, query, shortCode).Scan(&longURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return longURL, err
}