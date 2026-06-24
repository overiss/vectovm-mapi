package model

// LivenessResponse describes the service liveness probe payload.
type LivenessResponse struct {
	Status  string `json:"status" example:"ok"`
	Version string `json:"version" example:"v1.0.0"`
}

// ReadinessResponse describes the service readiness probe payload.
type ReadinessResponse struct {
	Status string `json:"status" example:"ready"`
	Error  string `json:"error,omitempty" example:""`
}

// NotReadyResponse is returned when readiness checks fail.
type NotReadyResponse struct {
	Status string `json:"status" example:"not_ready"`
	Error  string `json:"error" example:"permission denied"`
}
