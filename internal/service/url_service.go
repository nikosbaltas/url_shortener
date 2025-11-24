package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nikosbaltas/url-shortener/internal/database"
	appErrors "github.com/nikosbaltas/url-shortener/internal/errors"
	"github.com/nikosbaltas/url-shortener/internal/snowflake"
	"github.com/nikosbaltas/url-shortener/internal/utils"
)

type URLService struct {
	db        *database.Queries
	snowflake *snowflake.Generator
}

func NewURLService(db *database.Queries, sf *snowflake.Generator) *URLService {
	return &URLService{db: db, snowflake: sf}
}

func (s *URLService) ListURLs(ctx context.Context, params database.ListUrlsParams) ([]database.ShortUrl, error) {
	urls, err := s.db.ListUrls(ctx, params)
	if err != nil {
		return nil, appErrors.NewDatabaseError("Failed to list URLs", err)
	}
	if urls == nil {
		return []database.ShortUrl{}, nil
	}

	return urls, nil
}

func (s *URLService) ShortenURL(ctx context.Context, longURL string) (database.ShortUrl, error) {
	id, err := s.snowflake.Generate()
	if err != nil {
		return database.ShortUrl{}, appErrors.NewDatabaseError("Failed to generate URL ID", err)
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
		return database.ShortUrl{}, appErrors.NewDatabaseError("Failed to create short URL", err)
	}

	return shortenedObj, nil
}

func (s *URLService) GetLongURL(ctx context.Context, shortCode string) (database.ShortUrl, error) {
	obj, err := s.db.GetUrlByCode(ctx, shortCode)
	if err != nil {
		if err == pgx.ErrNoRows {
			return database.ShortUrl{}, appErrors.NewNotFoundError("Short URL not found")
		}
		return database.ShortUrl{}, appErrors.NewDatabaseError("Failed to retrieve URL", err)
	}

	if obj.ExpiresAt.Time.Before(time.Now()) {
		return database.ShortUrl{}, appErrors.NewExpiredError("This short URL has expired")
	}

	return obj, nil
}

func (s *URLService) IncrementClickCount(ctx context.Context, shortCode string) error {
	err := s.db.IncrementClickCount(ctx, shortCode)

	if err != nil {
		return appErrors.NewDatabaseError("Failed to increment click count", err)
	}

	return nil
}

func (s *URLService) DeleteURL(ctx context.Context, shortCode string) error {
	err := s.db.DeleteUrl(ctx, shortCode)
	if err != nil {
		return appErrors.NewDatabaseError("Failed to delete URL", err)
	}
	return nil
}
