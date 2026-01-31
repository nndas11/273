package logging

import (
	"log"
	"net/http"
	"time"
)

func AccessLog(service string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rid := GetRequestID(r.Context())
		log.Printf("[%s] inbound method=%s path=%s remote=%s request_id=%s", service, r.Method, r.URL.Path, r.RemoteAddr, rid)

		next.ServeHTTP(w, r)

		log.Printf("[%s] complete method=%s path=%s dur=%s request_id=%s", service, r.Method, r.URL.Path, time.Since(start), rid)
	})
}
