package grpc

import (
	"context"
	"time"

	pb "github.com/srayansh/ratelimiter/api/proto"
	"github.com/srayansh/ratelimiter/internal/limiter"
	"github.com/srayansh/ratelimiter/internal/metrics"
)

type Server struct {
	pb.UnimplementedRateLimiterServer
	limiter *limiter.Limiter
}

func NewServer(limiter *limiter.Limiter) *Server {
	return &Server{
		limiter: limiter,
	}
}

func (s *Server) CheckRateLimit(ctx context.Context, req *pb.CheckRateLimitRequest) (*pb.CheckRateLimitResponse, error) {
	start := time.Now()

	if req.Tokens == 0 {
		req.Tokens = 1
	}
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	config := limiter.Config{
		Algorithm:   limiter.AlgorithmType(req.Algorithm),
		MaxRequests: req.MaxRequests,
		Window:      time.Duration(req.WindowSeconds) * time.Second,
		Rate:        req.Rate,
		Capacity:    req.Capacity,
	}

	algoName := getAlgorithmName(req.Algorithm)
	metrics.RecordRequest(algoName, req.Namespace)

	allowed, remaining, retryAfter, err := s.limiter.Allow(ctx, req.Key, req.Namespace, req.Tokens, config)
	if err != nil {
		return nil, err
	}

	if allowed {
		metrics.RecordAllowed(algoName, req.Namespace)
	} else {
		metrics.RecordRejected(algoName, req.Namespace)
	}

	duration := time.Since(start).Seconds()
	metrics.RecordDuration(algoName, req.Namespace, duration)

	return &pb.CheckRateLimitResponse{
		Allowed:    allowed,
		Remaining:  remaining,
		ResetAfter: int64(config.Window.Seconds()),
		RetryAfter: int64(retryAfter.Seconds()),
	}, nil
}

func (s *Server) GetLimitInfo(ctx context.Context, req *pb.GetLimitInfoRequest) (*pb.GetLimitInfoResponse, error) {
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	config := limiter.Config{
		Algorithm: limiter.AlgorithmType(req.Algorithm),
	}

	remaining, err := s.limiter.GetInfo(ctx, req.Key, req.Namespace, config)
	if err != nil {
		return nil, err
	}

	return &pb.GetLimitInfoResponse{
		Remaining: remaining,
		Limit:     0,
	}, nil
}

func (s *Server) ResetLimit(ctx context.Context, req *pb.ResetLimitRequest) (*pb.ResetLimitResponse, error) {
	if req.Namespace == "" {
		req.Namespace = "default"
	}

	config := limiter.Config{
		Algorithm: limiter.AlgorithmType(req.Algorithm),
	}

	err := s.limiter.Reset(ctx, req.Key, req.Namespace, config)
	if err != nil {
		return &pb.ResetLimitResponse{Success: false}, err
	}

	return &pb.ResetLimitResponse{Success: true}, nil
}

func getAlgorithmName(algo pb.AlgorithmType) string {
	switch algo {
	case pb.AlgorithmType_TOKEN_BUCKET:
		return "token_bucket"
	case pb.AlgorithmType_SLIDING_WINDOW:
		return "sliding_window"
	case pb.AlgorithmType_LEAKY_BUCKET:
		return "leaky_bucket"
	case pb.AlgorithmType_FIXED_WINDOW:
		return "fixed_window"
	default:
		return "unknown"
	}
}
