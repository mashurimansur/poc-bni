# ── Build stage ─────────────────────────────────────────────────────────────
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o outbound-service .

# ── Runtime stage ────────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/outbound-service .

ENV APP_PORT=8083
ENV APP_ENV=production

EXPOSE 8083

CMD ["./outbound-service"]
