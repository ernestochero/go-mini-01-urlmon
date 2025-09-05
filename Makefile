.PHONY: tidy build test run bench

tidy:
	go mod tidy

build:
	go build -o bin/urlmon ./cmd/urlmon

test:
	go test ./...

run:
	go run ./cmd/urlmon --help

bench:
	go test -bench=. -benchmem ./...