# Stage 1: Build the gRPC server
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git gcc musl-dev softhsm pkcs11-helper-dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /softhsm-server ./cmd/softhsm-server

# Stage 2: Runtime
FROM alpine:3.20

RUN apk add --no-cache softhsm ca-certificates

# SoftHSM config + token directory
RUN mkdir -p /var/lib/softhsm/tokens && \
    echo "directories.tokendir = /var/lib/softhsm/tokens" > /etc/softhsm2.conf

COPY --from=builder /softhsm-server /usr/local/bin/softhsm-server

# Non-root user
RUN adduser -D -u 1000 hsm
RUN chown -R hsm:hsm /var/lib/softhsm
USER hsm

EXPOSE 5696

ENTRYPOINT ["/usr/local/bin/softhsm-server"]
