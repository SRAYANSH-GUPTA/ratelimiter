package http

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type Config struct {
	ServiceURL    string
	Key           string
	Namespace     string
	Algorithm     string
	MaxRequests   int64
	WindowSeconds int64
	Rate          float64
	Capacity      int64
}

type CheckRequest struct {
	Key           string  `json:"key"`
	Namespace     string  `json:"namespace"`
	Tokens        int64   `json:"tokens"`
	Algorithm     string  `json:"algorithm"`
	MaxRequests   int64   `json:"max_requests"`
	WindowSeconds int64   `json:"window_seconds"`
	Rate          float64 `json:"rate"`
	Capacity      int64   `json:"capacity"`
}

type CheckResponse struct {
	Allowed    bool  `json:"allowed"`
	Remaining  int64 `json:"remaining"`
	ResetAfter int64 `json:"reset_after"`
	RetryAfter int64 `json:"retry_after"`
}

func RateLimitMiddleware(config Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := checkRateLimit(config)
			if err != nil {
				http.Error(w, "Rate limiter service unavailable", http.StatusServiceUnavailable)
				return
			}

			if !allowed {
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func checkRateLimit(config Config) (bool, error) {
	req := CheckRequest{
		Key:           config.Key,
		Namespace:     config.Namespace,
		Tokens:        1,
		Algorithm:     config.Algorithm,
		MaxRequests:   config.MaxRequests,
		WindowSeconds: config.WindowSeconds,
		Rate:          config.Rate,
		Capacity:      config.Capacity,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return false, err
	}

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Post(config.ServiceURL+"/v1/check", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	var checkResp CheckResponse
	if err := json.Unmarshal(respBody, &checkResp); err != nil {
		return false, err
	}

	return checkResp.Allowed, nil
}
