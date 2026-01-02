# Multi-stage build for file-watcher with cache optimization
# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Install build dependencies (cached layer)
RUN apk add --no-cache git gcc musl-dev

WORKDIR /build

# Copy go mod files first for better caching
# This layer will be cached if go.mod/go.sum don't change
COPY go.mod go.sum* ./

# Download dependencies (cached if go.mod/go.sum unchanged)
# This is a separate layer to maximize cache hits
RUN go mod download

# Copy source code (this layer changes most frequently)
COPY *.go ./

# Build the application
# Note: GUI applications typically don't run well in containers
# This Dockerfile is for building the binary only
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o file-watcher -ldflags="-w -s" .

# Stage 2: Runtime (minimal)
FROM alpine:latest

# Install runtime dependencies for GUI (if needed for headless testing)
# Note: Fyne GUI requires X11/Wayland, which is not available in standard containers
# This image is primarily for building/testing the non-GUI components
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/file-watcher .

# Create default directories
RUN mkdir -p /app/config /app/logs

# Set environment variables
ENV CONFIG_DIR=/app/config
ENV LOG_DIR=/app/logs

# Note: This application is designed for desktop use with GUI
# Running in Docker requires X11 forwarding or headless mode modifications
# For production desktop use, build native binaries instead:
#   Windows: GOOS=windows go build -o file-watcher.exe
#   Linux:   GOOS=linux go build -o file-watcher
#   macOS:   GOOS=darwin go build -o file-watcher

CMD ["./file-watcher"]
