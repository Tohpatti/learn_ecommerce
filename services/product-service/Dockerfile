# ---------- builder ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Download dependencies dulu (layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/product-service ./cmd/main.go


# ---------- runner ----------
FROM alpine:3.19 AS runner

WORKDIR /app

ENV APP_ENV=production

# Install ca-certificates untuk HTTPS calls ke auth-service
RUN apk --no-cache add ca-certificates

# Copy hanya binary dari builder — tidak perlu Go runtime sama sekali
COPY --from=builder /app/bin/product-service .

EXPOSE 3002

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s \
    CMD wget -qO- http://localhost:3002/health || exit 1

CMD ["./product-service"]