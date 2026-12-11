.PHONY: build test install

build:
	go build -o pitain ./cmd/pitain

test:
	go test ./...

install:
	./install.sh