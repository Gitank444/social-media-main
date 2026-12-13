# Multi-stage build for minimal, secure production image
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install git and ca-certificates
RUN apk add --no-cache git ca-certificates

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build statically linked binary with stripped debug info
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server cmd/server/main.go

# Production minimal container
FROM alpine:3.20

WORKDIR /app

# Install ca-certificates and curl for health check
RUN apk --no-cache add ca-certificates curl tzdata

# Create data directory for SQLite persistent database
RUN mkdir -p /data && chmod 777 /data

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Environment configuration
ENV PORT=8080
ENV DB_PATH=/data/social.db

EXPOSE 8080

# Health check
HEALTHCHECK --interval=60s --timeout=5s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/server"]
