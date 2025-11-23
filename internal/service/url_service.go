package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/utils"
)

type URLService struct {
	db *database.Queries
}

func NewURLService(db *database.Queries) *URLService {
	return &URLService{db: db}
}

func (s *URLService) ListURLs(ctx context.Context, params database.ListUrlsParams) ([]database.ShortUrl, error) {
	urls, err := s.db.ListUrls(ctx, params)
	if err != nil {
		return nil, err
	}
	if urls == nil {
		return []database.ShortUrl{}, nil
	}

	return urls, nil
}

func (s *URLService) ShortenURL(ctx context.Context, longURL string) (database.ShortUrl, error) {
	id, err := s.db.GetNextUrlId(ctx)
	if err != nil {
		return database.ShortUrl{}, err
	}

	shortCode := utils.ToBase62(id)

	shortenedObj, err := s.db.CreateShortUrl(ctx, database.CreateShortUrlParams{
		ShortCode: shortCode,
		LongUrl:   longURL,
		ExpiresAt: pgtype.Timestamptz{
			Time:  time.Now().Add(24 * time.Hour),
			Valid: true,
		},
	})

	if err != nil {
		return database.ShortUrl{}, err
	}

	return shortenedObj, nil
}

func (s *URLService) GetLongURL(ctx context.Context, shortCode string) (database.ShortUrl, error) {
	obj, err := s.db.GetUrlByCode(ctx, shortCode)
	if err != nil {
		return database.ShortUrl{}, err
	}

	if obj.ExpiresAt.Time.Before(time.Now()) {
		return database.ShortUrl{}, errors.New("URL has expired")
	}

	return obj, nil
}

func (s *URLService) IncrementClickCount(ctx context.Context, shortCode string) error {
	err := s.db.IncrementClickCount(ctx, shortCode)

	if err != nil {
		return err
	}

	return nil
}

func (s *URLService) DeleteURL(ctx context.Context, shortCode string) error {
	err := s.db.DeleteUrl(ctx, shortCode)
	if err != nil {
		return err
	}
	return nil
}
