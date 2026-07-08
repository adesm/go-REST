package usecase

import (
	"rest-api/internal/modules/health"
)

type healthUsecase struct {
	// Usually dependencies like Repository would be injected here
}

// NewHealthUsecase creates a new instance of health usecase.
func NewHealthUsecase() health.Usecase {
	return &healthUsecase{}
}

func (u *healthUsecase) CheckHealth() (*health.HealthResponse, error) {
	// Business logic goes here
	return &health.HealthResponse{
		Status: "OK",
	}, nil
}
