package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nikosbaltas/url-shortener/internal/cache"
)

// DBPinger interface for database health checks
type DBPinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db    DBPinger
	cache *cache.RedisClient
}

func NewHealthHandler(db DBPinger, cache *cache.RedisClient) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.HealthCheck)
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	dbHealth := true
	cacheHealth := true

	errDB := h.db.Ping(ctx)

	if errDB != nil {
		dbHealth = false
	}

	errCache := h.cache.Ping(ctx)
	if errCache != nil {
		cacheHealth = false
	}

	var systemStatus string
	var httpStatus int

	if dbHealth && cacheHealth {
		systemStatus = "healthy"
		httpStatus = 200
	} else if dbHealth || cacheHealth {
		systemStatus = "degraded"
		httpStatus = 200
	} else {
		systemStatus = "unhealthy"
		httpStatus = 503
	}

	c.JSON(httpStatus, gin.H{
		"status": systemStatus,
		"services": gin.H{
			"postgres": boolToStatus(dbHealth),
			"redis":    boolToStatus(cacheHealth),
		},
	})
}

func boolToStatus(healthy bool) string {
	if healthy {
		return "up"
	}
	return "down"
}
