# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.25.5-alpine AS builder

# Install CA certificates in builder
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY *.go ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o notion-remover

# Final stage
FROM alpine:3.19

# Copy CA certificates from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/notion-remover .

# Keep container running for scheduled execution
CMD ["tail", "-f", "/dev/null"]