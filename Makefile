.PHONY: build test install

build:
	go build -o pitain ./cmd/pitain

test:
	go test ./...

install:
	go install ./cmd/pitain