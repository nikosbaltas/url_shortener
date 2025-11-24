package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	appErrors "github.com/nikosbaltas/url-shortener/internal/errors"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error code and message
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ShortURLResponse represents a short URL response
type ShortURLResponse struct {
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// respondWithError sends an error response based on the error type
func respondWithError(ctx *gin.Context, err error) {
	switch e := err.(type) {
	case *appErrors.NotFoundError:
		ctx.JSON(http.StatusNotFound, ErrorResponse{
			Error: ErrorDetail{
				Code:    e.Code,
				Message: e.Message,
			},
		})
	case *appErrors.ExpiredError:
		ctx.JSON(http.StatusGone, ErrorResponse{
			Error: ErrorDetail{
				Code:    e.Code,
				Message: e.Message,
			},
		})
	case *appErrors.ValidationError:
		ctx.JSON(http.StatusBadRequest, ErrorResponse{
			Error: ErrorDetail{
				Code:    e.Code,
				Message: e.Message,
			},
		})
	case *appErrors.DatabaseError:
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{
				Code:    e.Code,
				Message: "Database operation failed",
			},
		})
	case *appErrors.InternalError:
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{
				Code:    e.Code,
				Message: e.Message,
			},
		})
	default:
		ctx.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: ErrorDetail{
				Code:    appErrors.ErrCodeInternal,
				Message: "An unexpected error occurred",
			},
		})
	}
}

// respondWithSuccess sends a success response
func respondWithSuccess(ctx *gin.Context, statusCode int, data interface{}) {
	ctx.JSON(statusCode, data)
}
