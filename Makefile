build:
	go build -o bin/github-rankings .

test:
	go test ./...

lint:
	golangci-lint run ./...
