# Stage 1: Build VaultFlow React + Vite + Tailwind Dashboard
FROM node:20-alpine AS web-builder

WORKDIR /web
COPY web/package*.json ./
RUN npm install
COPY web/ ./
RUN npm run build

# Stage 2: Build Go WalletAPI Binary
FROM golang:alpine AS go-builder

WORKDIR /app
ENV GOTOOLCHAIN=auto

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/wallet-api ./cmd/main.go

# Stage 3: Tiny Unified Production Image (Go API + Built React UI on 1 URL!)
FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=go-builder /app/wallet-api /app/wallet-api
COPY --from=web-builder /web/dist /app/web/dist

EXPOSE 8080

CMD ["/app/wallet-api"]
