package main

import (
	"log"
	"net/http"

	middleware "github.com/srayansh/ratelimiter/pkg/middleware/http"
)

func main() {
	config := middleware.Config{
		ServiceURL:    "http://localhost:8081",
		Key:           "user123",
		Namespace:     "api",
		Algorithm:     "token_bucket",
		Rate:          10,
		Capacity:      100,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	handler := middleware.RateLimitMiddleware(config)(mux)

	log.Println("Server starting on :8082")
	log.Fatal(http.ListenAndServe(":8082", handler))
}
