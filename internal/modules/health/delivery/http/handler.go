package http

import (
	"rest-api/internal/modules/health"
	"rest-api/internal/pkg/response"
	
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	Usecase health.Usecase
}

// NewHealthHandler initializes the health endpoints.
func NewHealthHandler(r *gin.Engine, us health.Usecase) {
	handler := &HealthHandler{
		Usecase: us,
	}

	// Grouping routes
	api := r.Group("/api/v1")
	{
		api.GET("/health", handler.CheckHealth)
	}
}

// CheckHealth is the HTTP handler for health check.
func (h *HealthHandler) CheckHealth(c *gin.Context) {
	res, err := h.Usecase.CheckHealth()
	if err != nil {
		// Hand off error to middleware by attaching it to the context
		// In a real app, this `err` should be an `*errors.AppError`
		c.Error(err) 
		return
	}

	response.Success(c, res)
}
