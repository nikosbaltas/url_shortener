package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/service"
)

type URLHandler struct {
	service *service.URLService
	baseURL string
	logger  *slog.Logger
}

type CreateURLRequest struct {
	LongURL   string     `json:"long_url" binding:"required,url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func NewURLHandler(service *service.URLService, baseURL string, logger *slog.Logger) *URLHandler {
	return &URLHandler{
		service: service,
		baseURL: baseURL,
		logger:  logger,
	}
}

func (h *URLHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/urls", h.ListURLs)
	r.GET("/urls/:code", h.GetShortURLInfo)
	r.DELETE("/urls/:code", h.DeleteURL)
	r.POST("/urls", h.CreateShortURL)
	r.GET("/:code", h.RedirectToURL)
}


func (h *URLHandler) GetShortURLInfo(ctx *gin.Context) {
	code := ctx.Param("code")
	if code == "" {
		respondWithError(ctx, fmt.Errorf("empty code param provided"))
		return
	}
	shortURLInfo, err := h.service.GetURLInfo(ctx, code)

	if err != nil {
		respondWithError(ctx, err)
		return
	}
	respondWithSuccess(ctx, 200, shortURLInfo)
}

func (h *URLHandler) ListURLs(ctx *gin.Context) {
	urls, err := h.service.ListURLs(ctx.Request.Context(), database.ListUrlsParams{
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	respondWithSuccess(ctx, http.StatusOK, urls)
}

func (h *URLHandler) CreateShortURL(ctx *gin.Context) {
	var req CreateURLRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    "INVALID_INPUT",
				Message: err.Error(),
			},
		})
		return
	}

	url, err := h.service.ShortenURL(ctx.Request.Context(), req.LongURL)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	response := ShortURLResponse{
		ShortURL:  h.baseURL + url.ShortCode,
		LongURL:   url.LongUrl,
		ExpiresAt: url.ExpiresAt.Time,
	}

	respondWithSuccess(ctx, http.StatusCreated, response)
}

func (h *URLHandler) RedirectToURL(ctx *gin.Context) {
	code := ctx.Param("code")

	url, err := h.service.GetLongURL(ctx.Request.Context(), code)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	// Increment click count asynchronously (don't block redirect)
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := h.service.IncrementClickCount(bgCtx, code); err != nil {
			h.logger.Warn("Failed to increment click count",
				"short_code", code,
				"error", err)
		}
	}()

	ctx.Redirect(http.StatusFound, url.LongUrl)
}

func (h *URLHandler) DeleteURL(ctx *gin.Context) {
	code := ctx.Param("code")

	err := h.service.DeleteURL(ctx.Request.Context(), code)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	respondWithSuccess(ctx, http.StatusOK, gin.H{"message": "Shortened URL deleted successfully"})
}
