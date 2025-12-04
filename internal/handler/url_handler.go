package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/service"
)

type URLHandler struct {
	service *service.URLService
	baseURL string
}

type CreateURLRequest struct {
	LongURL   string     `json:"long_url" binding:"required,url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func NewURLHandler(service *service.URLService, baseURL string) *URLHandler {
	return &URLHandler{service: service, baseURL: baseURL}
}

func (h *URLHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/urls", h.ListURLs)
	// Add more routes here as you build them
	r.DELETE("/urls/:code", h.DeleteURL)
	r.POST("/urls", h.CreateShortURL)
	r.GET("/:code", h.RedirectToURL)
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
		_ = h.service.IncrementClickCount(bgCtx, code)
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
