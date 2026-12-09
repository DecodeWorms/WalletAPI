# Multi-stage production Dockerfile for WalletAPI (Render / Koyeb $0/month tier)
FROM golang:alpine AS builder

WORKDIR /app
ENV GOTOOLCHAIN=auto

# Install git and CA certificates for HTTPS (Neon Postgres & Upstash Redis TLS)
RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/wallet-api ./cmd/main.go

# Tiny runtime image (~15MB)
FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/wallet-api /app/wallet-api

EXPOSE 8080

CMD ["/app/wallet-api"]
