package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"serviceB/client"
	"serviceB/internal/dto"
	"serviceB/internal/logging"
	"time"
)

func Greeting(upstream *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rid := logging.GetRequestID(r.Context())

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		start := time.Now()
		upBody, upStatus, err := upstream.FetchGreeting(ctx, rid)
		if err != nil {
			// Core lab behavior: graceful degradation when Service A is unavailable
			log.Printf("[service-b] upstream failure dur=%s request_id=%s err=%v", time.Since(start), rid, err)

			writeJSON(w, http.StatusServiceUnavailable, dto.ErrorResponse{
				Error:     "upstream service A unavailable",
				Reason:    classifyNetworkError(err),
				RequestID: rid,
			})
			return
		}

		// If upstream returns non-2xx, treat as bad gateway (still graceful)
		if upStatus < 200 || upStatus >= 300 {
			log.Printf("[service-b] upstream non-2xx status=%d dur=%s request_id=%s", upStatus, time.Since(start), rid)
			writeJSON(w, http.StatusBadGateway, dto.ErrorResponse{
				Error:     "upstream returned an error response",
				Reason:    "bad_gateway",
				RequestID: rid,
			})
			return
		}

		log.Printf("[service-b] upstream ok dur=%s request_id=%s", time.Since(start), rid)

		writeJSON(w, http.StatusOK, dto.GreetingResponse{
			Message:      "Hello from Service B (fulfilled via upstream)",
			Consumer:     "service-b",
			FromUpstream: upBody,
			Time:         time.Now().Format(time.RFC3339Nano),
			RequestID:    rid,
		})
	}
}

func classifyNetworkError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return "connection_error"
	}
	return "unknown_network_error"
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
