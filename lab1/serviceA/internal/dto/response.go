package dto

type GreetingResponse struct {
	Message   string `json:"message"`
	Provider  string `json:"provider"`
	Time      string `json:"time"`
	RequestID string `json:"request_id"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
