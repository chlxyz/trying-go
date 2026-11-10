# --- Stage 1: Build the application ---
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy dependency manifests and download modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build a statically linked binary (CGO_ENABLED=0)
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o myapp .

# --- Stage 2: Final lightweight image ---
FROM alpine:3.22

# Install security certificates for making external HTTPS requests
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/myapp .

EXPOSE 8080

# /healthz is served by main.go; also proxied by the frontend nginx
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

CMD ["./myapp"]
