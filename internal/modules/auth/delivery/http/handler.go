package http

import (
	"rest-api/internal/modules/auth"
	"rest-api/internal/pkg/errors"
	"rest-api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Usecase auth.Usecase
}

func NewAuthHandler(r *gin.Engine, us auth.Usecase, authMiddleware gin.HandlerFunc) {
	handler := &AuthHandler{
		Usecase: us,
	}

	api := r.Group("/api/v1/auth")
	{
		// Public route
		api.POST("/login", handler.Login)

		// Protected route (requires login)
		api.GET("/me", authMiddleware, handler.GetProfile)
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req auth.LoginRequest
	
	// Bind and validate JSON payload based on domain structs tags
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewBadRequestError("Validation failed", err))
		return
	}

	res, err := h.Usecase.Login(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, res)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	// Retrieve values set by RequireAuth middleware
	userID, _ := c.Get("userID")
	email, _ := c.Get("email")

	// Return mock profile data for now
	profile := gin.H{
		"user_id": userID,
		"email":   email,
		"name":    "Authenticated User",
	}

	response.Success(c, profile)
}
