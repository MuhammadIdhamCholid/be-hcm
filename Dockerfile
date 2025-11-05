# ----------------------
# Stage 1: Builder
# ----------------------
FROM golang:1.25 AS builder

# Set working directory
WORKDIR /app

# Copy only go.mod and go.sum first (cache layer)
COPY go.mod go.sum ./

# Download dependencies (cacheable layer)
RUN go mod download

# Copy full source code
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o hcmosi main.go

# ----------------------
# Stage 2: Runtime (Distroless)
# ----------------------
FROM gcr.io/distroless/base-debian10

WORKDIR /app

# Copy binary and config folder from builder
COPY --from=builder /app/hcmosi .
COPY --from=builder /app/config ./config

# Expose port
EXPOSE 9090

# Run the binary
CMD ["./hcmosi"]
