package middleware

import (
	"log/slog"
	"net/http"
	"rest-api/internal/pkg/errors"
	"rest-api/internal/pkg/response"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ErrorHandler intercepts panics and unhandled errors, logging them and returning a standard response.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				traceID, _ := c.Get(TraceIDKey)
				slog.Error("Panic recovered",
					"error", err,
					"stack", string(debug.Stack()),
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"trace_id", traceID,
				)
				response.Error(c, http.StatusInternalServerError, "Internal Server Error", nil)
				c.Abort()
			}
		}()

		c.Next()

		// If there are errors attached to the gin context (e.g., using c.Error(err))
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			traceID, _ := c.Get(TraceIDKey)

			// Check if it's our custom AppError
			if appErr, ok := err.(*errors.AppError); ok {
				// Handle validation errors specifically if wrapped inside AppError
				if appErr.Err != nil {
					if validationErrs, isValidationErr := appErr.Err.(validator.ValidationErrors); isValidationErr {
						var errDetails []response.ErrorDetail
						for _, e := range validationErrs {
							errDetails = append(errDetails, response.ErrorDetail{
								Field:   e.Field(),
								Message: "Field validation failed on the '" + e.Tag() + "' tag", // Can be customized further
							})
						}
						appErr.Errors = errDetails
					}
					
					// Log the internal error
					slog.Error("Application error",
						"message", appErr.Message,
						"internal_error", appErr.Err.Error(),
						"path", c.Request.URL.Path,
						"trace_id", traceID,
					)
				} else {
					slog.Warn("Application error", "message", appErr.Message, "trace_id", traceID)
				}
				response.Error(c, appErr.Code, appErr.Message, appErr.Errors)
			} else {
				// Also handle plain validation errors passed directly via c.Error(err)
				if validationErrs, isValidationErr := err.(validator.ValidationErrors); isValidationErr {
					var errDetails []response.ErrorDetail
					for _, e := range validationErrs {
						errDetails = append(errDetails, response.ErrorDetail{
							Field:   e.Field(),
							Message: "Field validation failed on the '" + e.Tag() + "' tag",
						})
					}
					slog.Warn("Validation error", "error", err.Error(), "trace_id", traceID)
					response.Error(c, http.StatusBadRequest, "Validation failed", errDetails)
					c.Abort()
					return
				}

				// Unhandled standard error
				slog.Error("Unhandled error", "error", err.Error(), "trace_id", traceID)
				response.Error(c, http.StatusInternalServerError, "Internal Server Error", nil)
			}
			c.Abort()
		}
	}
}
