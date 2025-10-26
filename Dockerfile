# Stage 1: Build the Go binary
FROM golang:1.23 AS builder

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/http/main.go

# Stage 2: Create a minimal image
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary only — no .env files
COPY --from=builder /app/main .
# COPY --from=builder /app/docs/* ./docs/
COPY --from=builder /app/templates/* ./templates/
EXPOSE 8080

CMD ["./main"]
