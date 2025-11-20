package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	pb "github.com/srayansh/ratelimiter/api/proto"
	"github.com/srayansh/ratelimiter/internal/config"
	"github.com/srayansh/ratelimiter/internal/limiter"
	grpcserver "github.com/srayansh/ratelimiter/internal/server/grpc"
	httpserver "github.com/srayansh/ratelimiter/internal/server/http"
	"github.com/srayansh/ratelimiter/internal/storage"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Printf("Failed to load config, using defaults: %v", err)
		cfg = &config.Config{
			Server: config.ServerConfig{
				GRPCPort:     8080,
				HTTPPort:     8081,
				ReadTimeout:  5 * time.Second,
				WriteTimeout: 10 * time.Second,
			},
			Redis: config.RedisConfig{
				Addr:     "localhost:6379",
				Password: "",
				DB:       0,
			},
		}
	}

	redisStorage, err := storage.NewRedisStorage(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisStorage.Close()

	rateLimiter := limiter.NewLimiter(redisStorage)

	grpcSrv := grpc.NewServer()
	pb.RegisterRateLimiterServer(grpcSrv, grpcserver.NewServer(rateLimiter))

	httpSrv := httpserver.NewServer(rateLimiter)

	go func() {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
		if err != nil {
			log.Fatalf("Failed to listen on gRPC port: %v", err)
		}
		log.Printf("gRPC server listening on :%d", cfg.Server.GRPCPort)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	go func() {
		log.Printf("HTTP server listening on :%d", cfg.Server.HTTPPort)
		if err := httpSrv.Start(fmt.Sprintf(":%d", cfg.Server.HTTPPort)); err != nil {
			log.Fatalf("Failed to serve HTTP: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down servers...")

	grpcSrv.GracefulStop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisStorage.Ping(ctx); err == nil {
		log.Println("Redis connection closed gracefully")
	}

	log.Println("Server shutdown complete")
}
