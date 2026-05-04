# ==========================================
# Production Dockerfile for AnyPOS Backend
# Multi-stage build for minimal image size
# ==========================================

# ------------------- Stage 1: Builder -------------------
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Install golang-migrate CLI for production migrations
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -a -installsuffix cgo \
    -o bin/api \
    ./cmd/api/main.go

# ------------------- Stage 2: Final -------------------
FROM alpine:3.19

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user for security
RUN addgroup -g 1000 -S anypos && \
    adduser -u 1000 -S anypos -G anypos

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/api /app/api

# Copy golang-migrate CLI (needed for production migrations)
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate

# Copy migration files (needed for golang-migrate in production)
COPY --from=builder /app/migrations /app/migrations

# Copy scripts
COPY --from=builder /app/scripts /app/scripts

# Set ownership
RUN chown -R anypos:anypos /app

# Switch to non-root user
USER anypos

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the binary
CMD ["/app/api"]
