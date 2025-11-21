.PHONY: build run test proto docker-build docker-up docker-down k8s-deploy k8s-delete clean

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v -race -coverprofile=coverage.out ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/ratelimiter.proto

docker-build:
	docker build -t ratelimiter:latest -f deployments/docker/Dockerfile .

docker-up:
	docker-compose -f deployments/docker/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker/docker-compose.yml down

k8s-deploy:
	kubectl apply -f deployments/kubernetes/configmap.yaml
	kubectl apply -f deployments/kubernetes/redis.yaml
	kubectl apply -f deployments/kubernetes/deployment.yaml
	kubectl apply -f deployments/kubernetes/service.yaml

k8s-delete:
	kubectl delete -f deployments/kubernetes/service.yaml
	kubectl delete -f deployments/kubernetes/deployment.yaml
	kubectl delete -f deployments/kubernetes/redis.yaml
	kubectl delete -f deployments/kubernetes/configmap.yaml

clean:
	rm -rf bin/
	rm -f coverage.out

lint:
	golangci-lint run

deps:
	go mod download
	go mod tidy

benchmark:
	go test -bench=. -benchmem ./internal/algorithms/
