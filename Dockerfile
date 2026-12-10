FROM golang:1.25-alpine AS builder

WORKDIR /app

# gcc/musl-dev: go-sqlite3 requires cgo
RUN apk add --no-cache git gcc musl-dev

# Copy plate-auth module first
COPY plate-auth/ ./plate-auth/

# Copy flows go mod files
COPY flows/go.mod flows/go.sum ./flows/
WORKDIR /app/flows
RUN go mod download

# Copy flows source code
COPY flows/ .

# Build the binary
RUN CGO_ENABLED=1 GOOS=linux go build -o flows .

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS calls
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/flows/flows .
COPY --from=builder /app/flows/config.yaml .

# Expose port
EXPOSE 8086

# Run the service
CMD ["./flows", "serve"]
