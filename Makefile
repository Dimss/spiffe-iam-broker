REGISTRY ?= docker.io/dimssss

build:
	go build ./cmd/broker

image:
	podman build \
      --manifest spiffe-iam-broker \
      --platform linux/arm64,linux/amd64 \
      -f Containerfile .
	podman manifest push spiffe-iam-broker $(REGISTRY)/spiffe-iam-broker:latest