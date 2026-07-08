package health

// HealthResponse represents the health status of the API.
type HealthResponse struct {
	Status string `json:"status"`
}

// Usecase defines the interface for health business logic.
type Usecase interface {
	CheckHealth() (*HealthResponse, error)
}
