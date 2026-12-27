.PHONY: build run demo test vet fmt

build:
	go build -o bin/pos ./cmd/pos

run:
	go run ./cmd/pos

demo:
	go run ./cmd/pos -demo

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .
