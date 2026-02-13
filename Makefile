.PHONY: build test vet fmt lint check

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofumpt -w .

lint:
	staticcheck ./...

check: fmt vet lint test
