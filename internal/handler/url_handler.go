package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nikosbaltas/url-shortener/internal/aggregator"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/service"
	"github.com/nikosbaltas/url-shortener/internal/utils"
)

type URLHandler struct {
	service         *service.URLService
	baseURL         string
	logger          *slog.Logger
	clickAggregator aggregator.ClickAggregator
}

type CreateURLRequest struct {
	LongURL   string     `json:"long_url" binding:"required,url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type UpdateURLRequest struct {
	ShortCode *string    `json:"short_code,omitempty"`
	LongURL   *string    `json:"long_url,omitempty" binding:"omitempty,url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func NewURLHandler(service *service.URLService, baseURL string, logger *slog.Logger, clickAggregator aggregator.ClickAggregator) *URLHandler {
	return &URLHandler{
		service:         service,
		baseURL:         baseURL,
		logger:          logger,
		clickAggregator: clickAggregator,
	}
}

func (h *URLHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/urls", h.ListURLs)
	r.GET("/urls/:code", h.GetShortURLInfo)
	r.DELETE("/urls/:code", h.DeleteURL)
	r.POST("/urls", h.CreateShortURL)
	r.PUT("/urls/:id", h.UpdateURL)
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

	// Increment click count via aggregator (non-blocking, batched)
	h.clickAggregator.Increment(code)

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

func (h *URLHandler) UpdateURL(ctx *gin.Context) {
	idParam := ctx.Param("id")
	if idParam == "" {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    "INVALID_INPUT",
				Message: "URL ID is required",
			},
		})
		return
	}

	var id int64
	if _, err := fmt.Sscanf(idParam, "%d", &id); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    "INVALID_INPUT",
				Message: "Invalid URL ID format",
			},
		})
		return
	}

	var req UpdateURLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    "INVALID_INPUT",
				Message: err.Error(),
			},
		})
		return
	}

	// Validate that at least one field is provided for update
	if req.ShortCode == nil && req.LongURL == nil && req.ExpiresAt == nil {
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    "INVALID_INPUT",
				Message: "At least one field must be provided for update",
			},
		})
		return
	}

	// Validate short_code format if provided
	if req.ShortCode != nil {
		if err := utils.ValidateShortCode(*req.ShortCode); err != nil {
			ctx.JSON(http.StatusBadRequest, ErrorResponse{
				Error: ErrorDetail{
					Code:    "INVALID_INPUT",
					Message: err.Error(),
				},
			})
			return
		}
	}

	err := h.service.UpdateURL(ctx.Request.Context(), id, req.ShortCode, req.LongURL, req.ExpiresAt)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	// Fetch the updated URL to return in response
	updatedURL, err := h.service.GetUrlInfoById(ctx.Request.Context(), int(id))
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	respondWithSuccess(ctx, http.StatusOK, updatedURL)
}

