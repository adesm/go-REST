package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
}

type StandardResponse struct {
	Success bool          `json:"success"`
	Data    interface{}   `json:"data,omitempty"`
	Message string        `json:"error,omitempty"`
	Errors  []ErrorDetail `json:"errors,omitempty"`
	TraceID string        `json:"trace_id,omitempty"`
}

// Success writes a successful JSON response to the context.
func Success(c *gin.Context, data interface{}) {
	// traceID, _ := c.Get("trace_id")

	c.JSON(http.StatusOK, StandardResponse{
		Success: true,
		Data:    data,
		// TraceID: traceID.(string),
	})
}

// SuccessCreated writes a 201 Created JSON response to the context.
func SuccessCreated(c *gin.Context, data interface{}) {
	// traceID, _ := c.Get("trace_id")

	c.JSON(http.StatusCreated, StandardResponse{
		Success: true,
		Data:    data,
		// TraceID: traceID.(string),
	})
}

// Error writes an error JSON response to the context.
func Error(c *gin.Context, statusCode int, message string, errors []ErrorDetail) {
	var traceIDStr string
	if traceID, exists := c.Get("trace_id"); exists {
		traceIDStr, _ = traceID.(string)
	}

	c.JSON(statusCode, StandardResponse{
		Success: false,
		Message: message,
		Errors:  errors,
		TraceID: traceIDStr,
	})
}
