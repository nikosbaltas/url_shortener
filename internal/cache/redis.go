package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// PartialShortUrl represents the minimal data cached for URL redirects.
// This explicitly shows that only redirect-critical fields are cached,
// while analytics fields (ID, CreatedAt, ClickCount) remain in the database.
type PartialShortUrl struct {
	ShortCode string    `json:"short_code"`
	LongUrl   string    `json:"long_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type RedisClient struct {
	client *redis.Client
}

type Config struct {
	Addr     string
	Password string
	DB       int
}

func NewRedisClient(cfg Config) *RedisClient {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	return &RedisClient{client: client}
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

func (r *RedisClient) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// SetPartialURL caches a partial URL object optimized for redirects
func (r *RedisClient) SetPartialURL(ctx context.Context, partial PartialShortUrl) error {
	if partial.ShortCode == "" || partial.LongUrl == "" {
		return fmt.Errorf("shortCode or longURL is empty")
	}

	key := fmt.Sprintf("shorturl:%s", partial.ShortCode)

	// Serialize to JSON
	data, err := json.Marshal(partial)
	if err != nil {
		return fmt.Errorf("failed to marshal partial URL: %w", err)
	}

	// Calculate TTL from expiration time
	ttl := time.Until(partial.ExpiresAt)
	if ttl <= 0 {
		return nil // Don't cache expired URLs
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to cache URL: %w", err)
	}

	return nil
}

// GetPartialURL retrieves a partial URL object from cache
// Returns empty PartialShortUrl{} and nil error on cache miss
func (r *RedisClient) GetPartialURL(ctx context.Context, shortCode string) (PartialShortUrl, error) {
	if shortCode == "" {
		return PartialShortUrl{}, fmt.Errorf("shortCode is empty")
	}

	key := fmt.Sprintf("shorturl:%s", shortCode)

	data, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		// Cache miss - return empty struct (not an error)
		return PartialShortUrl{}, nil
	}
	if err != nil {
		return PartialShortUrl{}, fmt.Errorf("failed to get URL from cache: %w", err)
	}

	var partial PartialShortUrl
	if err := json.Unmarshal([]byte(data), &partial); err != nil {
		return PartialShortUrl{}, fmt.Errorf("failed to unmarshal cached URL: %w", err)
	}

	return partial, nil
}

func (r *RedisClient) DeleteURL(ctx context.Context, shortCode string) (bool, error) {
	if shortCode == "" {
		return false, fmt.Errorf("short code provided is empty")
	}

	key := fmt.Sprintf("shorturl:%s", shortCode)

	count, err := r.client.Del(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to delete key %s: %w", shortCode, err)
	}

	if count == 0 {
		return false, nil
	}

	return true, nil
}
