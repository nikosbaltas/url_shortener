package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nikosbaltas/url-shortener/internal/cache"
	"github.com/nikosbaltas/url-shortener/internal/database"
	appErrors "github.com/nikosbaltas/url-shortener/internal/errors"
	"github.com/nikosbaltas/url-shortener/internal/snowflake"
	"github.com/nikosbaltas/url-shortener/internal/utils"
)

type URLService struct {
	db        *database.Queries
	snowflake *snowflake.Generator
	cache     *cache.RedisClient
	logger    *slog.Logger
}

func NewURLService(db *database.Queries, sf *snowflake.Generator, cache *cache.RedisClient, logger *slog.Logger) *URLService {
	return &URLService{
		db:        db,
		snowflake: sf,
		cache:     cache,
		logger:    logger,
	}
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

	// Cache the newly created URL
	partialShortUrl := cache.PartialShortUrl{
		ShortCode: shortenedObj.ShortCode,
		LongUrl:   shortenedObj.LongUrl,
		ExpiresAt: shortenedObj.ExpiresAt.Time,
	}

	if cacheErr := s.cache.SetPartialURL(ctx, partialShortUrl); cacheErr != nil {
		s.logger.Warn("Failed to cache shortened URL",
			"short_code", shortenedObj.ShortCode,
			"error", cacheErr)
	}

	return shortenedObj, nil
}

func (s *URLService) GetLongURL(ctx context.Context, shortCode string) (database.ShortUrl, error) {
	// Try cache first
	cachedURL, cacheErr := s.cache.GetPartialURL(ctx, shortCode)
	if cacheErr != nil {
		s.logger.Warn("Cache lookup failed",
			"short_code", shortCode,
			"error", cacheErr)
	}

	if cachedURL.ShortCode != "" {
		// Check for expiration
		if cachedURL.ExpiresAt.Before(time.Now()) {
			return database.ShortUrl{}, appErrors.NewExpiredError("This short url has expired")
		}

		return database.ShortUrl{
			ShortCode: cachedURL.ShortCode,
			LongUrl:   cachedURL.LongUrl,
			ExpiresAt: pgtype.Timestamptz{
				Time:  cachedURL.ExpiresAt,
				Valid: true,
			},
		}, nil
	}

	// Cache miss - query database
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

	// Cache the database result for next time
	partialURL := cache.PartialShortUrl{
		ShortCode: obj.ShortCode,
		LongUrl:   obj.LongUrl,
		ExpiresAt: obj.ExpiresAt.Time,
	}

	if cacheErr := s.cache.SetPartialURL(ctx, partialURL); cacheErr != nil {
		s.logger.Warn("Failed to cache URL",
			"short_code", shortCode,
			"error", cacheErr)
	}

	return obj, nil
}

func (s *URLService) GetURLInfo(ctx context.Context, shortCode string) (database.ShortUrl, error) {
	urlInfo, err := s.db.GetUrlByCode(ctx, shortCode)

	if err == pgx.ErrNoRows {
		return database.ShortUrl{}, appErrors.NewNotFoundError("Short URL not found")
	}

	if err != nil {
		return database.ShortUrl{}, appErrors.NewDatabaseError("failed to retrieve url information", err)
	}

	return urlInfo, nil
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

	// Invalidate cache
	if _, cacheErr := s.cache.DeleteURL(ctx, shortCode); cacheErr != nil {
		s.logger.Warn("Failed to invalidate cache",
			"short_code", shortCode,
			"error", cacheErr)
	}

	return nil
}
