# Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install compilation headers and C dependencies for libwebp
RUN apk add --no-cache git gcc g++ musl-dev libwebp-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build with CGO enabled
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o file-service main.go

# Production Stage
FROM alpine:3.20

WORKDIR /app

# Install runtime dependencies for webp and system certificates
RUN apk --no-cache add ca-certificates tzdata libwebp

COPY --from=builder /app/file-service .
COPY .env .env

EXPOSE 8080

CMD ["./file-service"]