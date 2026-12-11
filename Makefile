.PHONY: build test install

build:
	go build -o pitain ./cmd/pitain

test:
	go test ./...

install:
	go install ./cmd/pitain

llamacpp:
	LLAMACPP_FLAVOR="-cuda13" podman compose -f compose.deps.yaml --profile llamacpp run --entrypoint '/bin/bash' --rm llamacpp
