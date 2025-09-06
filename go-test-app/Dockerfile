# Build arguments
ARG GO_VERSION=1.24.4
ARG APP_NAME=go-test-app
ARG BUILD_ENV=production

# Development stage - includes dev tools and source code
FROM golang:${GO_VERSION}-alpine AS development
LABEL stage=development

# Install development dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files first for better caching
COPY . .
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Install air for hot reloading in development
RUN go install github.com/air-verse/air@latest

# Expose port
EXPOSE 8080

# Development command with hot reload
CMD ["air", "-c", ".air.toml"]

# Builder stage - compiles the application
FROM golang:${GO_VERSION}-alpine AS builder
LABEL stage=builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build arguments for compile-time configuration
ARG BUILD_ENV
ARG VERSION=dev
ARG COMMIT_SHA=unknown

# Build the binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.CommitSHA=${COMMIT_SHA} -X main.BuildEnv=${BUILD_ENV}" \
    -a -installsuffix cgo \
    -o ${APP_NAME:-go-test-app} \
    ./cmd/server

# Test stage - runs tests and linting
FROM builder AS test
RUN go test -v -race -coverprofile=coverage.out ./...
RUN go vet ./...

# Production stage - minimal runtime image
FROM scratch AS production
LABEL stage=production
LABEL maintainer="test@example.com"
LABEL version="1.0.0"
LABEL description="Go test application for Dagger"

# Import from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Copy binary
ARG APP_NAME=go-test-app
COPY --from=builder /app/${APP_NAME} /app

# Use non-root user (create in builder stage)
USER 1001:1001

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/app", "-healthcheck"]

# Environment variables
ENV GIN_MODE=release
ENV PORT=8080

# Run the binary
ENTRYPOINT ["/app"]