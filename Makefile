.PHONY: build run-mcp run-agent test fmt vet tidy clean

build:
	go build -o bin/ ./cmd/...

run-mcp:
	go run ./cmd/mcp-server

run-agent:
	go run ./cmd/agent

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin/
