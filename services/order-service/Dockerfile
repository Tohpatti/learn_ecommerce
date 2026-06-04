# ---------- builder ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o bin/order-service ./cmd/main.go


# ---------- runner ----------
FROM alpine:3.19 AS runner

WORKDIR /app

ENV APP_ENV=production

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/bin/order-service .

EXPOSE 3003

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s \
    CMD wget -qO- http://localhost:3003/health || exit 1

CMD ["./order-service"]