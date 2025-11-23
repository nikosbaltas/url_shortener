package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/service"
)

type URLHandler struct {
	service *service.URLService
}

type CreateURLRequest struct {
	LongURL   string     `json:"long_url" binding:"required,url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func NewURLHandler(service *service.URLService) *URLHandler {
	return &URLHandler{service: service}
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, urls)
}

func (h *URLHandler) CreateShortURL(ctx *gin.Context) {
	var req CreateURLRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	url, err := h.service.ShortenURL(ctx.Request.Context(), req.LongURL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"short_url":  "http://localhost:8000/" + url.ShortCode,
		"long_url":   url.LongUrl,
		"expires_at": url.ExpiresAt,
	})
}

func (h *URLHandler) RedirectToURL(ctx *gin.Context) {
	code := ctx.Param("code")

	url, err := h.service.GetLongURL(ctx.Request.Context(), code)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	ctx.Redirect(http.StatusFound, url.LongUrl)
}

func (h *URLHandler) DeleteURL(ctx *gin.Context) {
	code := ctx.Param("code")

	err := h.service.DeleteURL(ctx.Request.Context(), code)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{"success": "Shortened URL deleted"})
}
