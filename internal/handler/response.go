package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	appErrors "github.com/nikosbaltas/url-shortener/internal/errors"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ShortURLResponse struct {
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type SuccessResponse struct {
	Data any `json:"data"`
}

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
	case *appErrors.ConflictError:
		ctx.JSON(http.StatusConflict, ErrorResponse{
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

func respondWithSuccess(ctx *gin.Context, statusCode int, data interface{}) {
	ctx.JSON(statusCode, data)
}
