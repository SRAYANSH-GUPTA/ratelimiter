#!/bin/bash

echo "Testing Token Bucket Algorithm"
curl -X POST http://localhost:8081/v1/check \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user123",
    "namespace": "api",
    "algorithm": "token_bucket",
    "rate": 10,
    "capacity": 100
  }'

echo -e "\n\nTesting Sliding Window Algorithm"
curl -X POST http://localhost:8081/v1/check \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user456",
    "namespace": "api",
    "algorithm": "sliding_window",
    "max_requests": 50,
    "window_seconds": 60
  }'

echo -e "\n\nTesting Fixed Window Algorithm"
curl -X POST http://localhost:8081/v1/check \
  -H "Content-Type: application/json" \
  -d '{
    "key": "user789",
    "namespace": "api",
    "algorithm": "fixed_window",
    "max_requests": 100,
    "window_seconds": 3600
  }'

echo -e "\n\nChecking Health"
curl http://localhost:8081/health/live
echo ""
