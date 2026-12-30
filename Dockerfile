# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Trust extra root CAs (e.g. a TLS-inspecting corporate proxy) placed in certs/*.crt
COPY certs/ /tmp/certs/
RUN for c in /tmp/certs/*.crt; do if [ -f "$c" ]; then cat "$c" >> /etc/ssl/certs/ca-certificates.crt; fi; done

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/app

# Final stage
FROM alpine:latest

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/app .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./app"]
