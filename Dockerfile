# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
# Use GOPRIVATE for private repos and configure git to use token auth
ARG GOPRIVATE=github.com/gosupa/*
ARG GITHUB_TOKEN
ENV GOPRIVATE=${GOPRIVATE}
RUN git config --global url."https://${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -a -installsuffix cgo -ldflags="-s -w" -o /app/main ./cmd/app

# Final stage
FROM alpine:latest

# create non-root user
RUN adduser -D -u 1000 appuser

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main /app/main
COPY .env.development .env.development
COPY .env.production .env.production

# ensure ownership and permissions
RUN chown appuser:appuser /app/main && chmod 755 /app/main

USER appuser

# Expose port
EXPOSE 50051

# Run the application
ENTRYPOINT ["/app/main"]
