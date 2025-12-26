FROM golang:1.25.5-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum Makefile ./
RUN go mod download
COPY cmd ./cmd
COPY pkg ./pkg
RUN make build

FROM fedora:44
COPY --from=builder /app/broker /usr/local/bin/broker
ENTRYPOINT [ "/usr/local/bin/broker" ]
