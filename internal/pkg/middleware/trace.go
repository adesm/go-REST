package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const TraceIDKey = "trace_id"

// TraceIDMiddleware generates a unique trace ID for each request.
func TraceIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if a request ID was passed by an upstream proxy/gateway
		traceID := c.GetHeader("X-Request-Id")
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// Set the trace ID in the Gin context for handlers and other middlewares
		c.Set(TraceIDKey, traceID)

		// Set the trace ID in the response header
		c.Writer.Header().Set("X-Request-Id", traceID)

		c.Next()
	}
}
