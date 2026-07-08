package middleware

import (
	"strings"
	"rest-api/internal/pkg/errors"
	"rest-api/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// RequireAuth extracts and validates the JWT from Authorization header.
func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Error(errors.NewUnauthorizedError("Authorization header is missing"))
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Error(errors.NewUnauthorizedError("Invalid Authorization format, must be 'Bearer <token>'"))
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := jwt.ValidateToken(tokenStr, jwtSecret)
		if err != nil {
			c.Error(errors.NewUnauthorizedError("Invalid or expired token"))
			c.Abort()
			return
		}

		// Store user data in Gin context for handlers to access
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}
