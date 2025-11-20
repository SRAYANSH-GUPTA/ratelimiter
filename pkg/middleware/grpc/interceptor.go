package grpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/srayansh/ratelimiter/api/proto"
)

type Config struct {
	Client        pb.RateLimiterClient
	Key           string
	Namespace     string
	Algorithm     pb.AlgorithmType
	MaxRequests   int64
	WindowSeconds int64
	Rate          float64
	Capacity      int64
}

func UnaryInterceptor(config Config) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		checkReq := &pb.CheckRateLimitRequest{
			Key:           config.Key,
			Namespace:     config.Namespace,
			Tokens:        1,
			Algorithm:     config.Algorithm,
			MaxRequests:   config.MaxRequests,
			WindowSeconds: config.WindowSeconds,
			Rate:          config.Rate,
			Capacity:      config.Capacity,
		}

		resp, err := config.Client.CheckRateLimit(ctx, checkReq)
		if err != nil {
			return nil, status.Errorf(codes.Unavailable, "rate limiter unavailable: %v", err)
		}

		if !resp.Allowed {
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded")
		}

		return handler(ctx, req)
	}
}
