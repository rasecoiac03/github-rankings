.PHONY: build test vet lint fmt

build:
	go build -o bin/github-rankings .

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .
