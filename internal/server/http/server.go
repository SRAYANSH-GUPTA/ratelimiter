package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/srayansh/ratelimiter/internal/limiter"
	"github.com/srayansh/ratelimiter/internal/metrics"
)

type Server struct {
	limiter *limiter.Limiter
	router  *gin.Engine
}

type CheckRequest struct {
	Key          string  `json:"key" binding:"required"`
	Namespace    string  `json:"namespace"`
	Tokens       int64   `json:"tokens"`
	Algorithm    string  `json:"algorithm" binding:"required"`
	MaxRequests  int64   `json:"max_requests"`
	WindowSeconds int64  `json:"window_seconds"`
	Rate         float64 `json:"rate"`
	Capacity     int64   `json:"capacity"`
}

type CheckResponse struct {
	Allowed    bool  `json:"allowed"`
	Remaining  int64 `json:"remaining"`
	ResetAfter int64 `json:"reset_after"`
	RetryAfter int64 `json:"retry_after"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

func NewServer(limiter *limiter.Limiter) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	s := &Server{
		limiter: limiter,
		router:  router,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.POST("/v1/check", s.handleCheck)
	s.router.GET("/health/live", s.handleLiveness)
	s.router.GET("/health/ready", s.handleReadiness)
	s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))
}

func (s *Server) handleCheck(c *gin.Context) {
	var req CheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Tokens == 0 {
		req.Tokens = 1
	}
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	algo := parseAlgorithm(req.Algorithm)
	config := limiter.Config{
		Algorithm:   algo,
		MaxRequests: req.MaxRequests,
		Window:      time.Duration(req.WindowSeconds) * time.Second,
		Rate:        req.Rate,
		Capacity:    req.Capacity,
	}

	metrics.RecordRequest(req.Algorithm, req.Namespace)

	allowed, remaining, retryAfter, err := s.limiter.Allow(c.Request.Context(), req.Key, req.Namespace, req.Tokens, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if allowed {
		metrics.RecordAllowed(req.Algorithm, req.Namespace)
	} else {
		metrics.RecordRejected(req.Algorithm, req.Namespace)
	}

	resp := CheckResponse{
		Allowed:    allowed,
		Remaining:  remaining,
		ResetAfter: int64(config.Window.Seconds()),
		RetryAfter: int64(retryAfter.Seconds()),
	}

	c.Header("X-RateLimit-Limit", "100")
	c.Header("X-RateLimit-Remaining", string(rune(remaining)))
	c.Header("X-RateLimit-Reset", string(rune(resp.ResetAfter)))

	if allowed {
		c.JSON(http.StatusOK, resp)
	} else {
		c.JSON(http.StatusTooManyRequests, resp)
	}
}

func (s *Server) handleLiveness(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "alive"})
}

func (s *Server) handleReadiness(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "ready"})
}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}

func parseAlgorithm(algo string) limiter.AlgorithmType {
	switch algo {
	case "token_bucket":
		return limiter.TokenBucket
	case "sliding_window":
		return limiter.SlidingWindow
	case "leaky_bucket":
		return limiter.LeakyBucket
	case "fixed_window":
		return limiter.FixedWindow
	default:
		return limiter.TokenBucket
	}
}
