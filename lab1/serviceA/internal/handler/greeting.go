package handler

import (
	"encoding/json"
	"net/http"
	"serviceA/internal/dto"
	"serviceA/internal/logging"
	"time"
)

func Greeting(w http.ResponseWriter, r *http.Request) {
	rid := logging.GetRequestID(r.Context())

	resp := dto.GreetingResponse{
		Message:   "Hello from Service A",
		Provider:  "service-a",
		Time:      time.Now().Format(time.RFC3339Nano),
		RequestID: rid,
	}
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
