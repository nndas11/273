package dto

type GreetingResponse struct {
	Message      string `json:"message"`
	Consumer     string `json:"consumer"`
	FromUpstream any    `json:"from_upstream,omitempty"`
	Time         string `json:"time"`
	RequestID    string `json:"request_id"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
