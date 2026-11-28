package rest

import "eyetracking/internal/pkg/metrics"

type HealthResponse struct {
	Status  string           `json:"status"`
	Metrics metrics.Snapshot `json:"metrics"`
}

type ErrorAttributes struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorAttributes `json:"error"`
}
