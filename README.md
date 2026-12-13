# VaultFlow — High-Concurrency Distributed Fintech Wallet & Settlement Engine

> **Live Production Demo (PC & Mobile):** [https://walletapi-production-ed984fde.up.railway.app](https://walletapi-production-ed984fde.up.railway.app)  
> **Health Endpoint:** [https://walletapi-production-ed984fde.up.railway.app/health](https://walletapi-production-ed984fde.up.railway.app/health)

A full-stack, production-grade **distributed financial wallet, Double-Entry ledger, and real-time settlement engine** built with **Go (Golang)**, **PostgreSQL**, **Redis**, **Apache Kafka / Transactional Outbox**, and **React + Tailwind CSS**.

Designed to guarantee strict financial correctness under high concurrency — preventing double-spends, race conditions, circular deadlocks, and dual-write event loss.

---

## Try the Live Demo in 60 Seconds

1. Open **[VaultFlow Live](https://walletapi-production-ed984fde.up.railway.app)** and register two sandbox accounts (each account starts with **₦50,000.00** stored safely in `int64` Kobo).
2. Send a P2P transfer by recipient email and click **Track Live Movement** to watch the 3-stage settlement pipeline animate in real time:  
   **`INITIATED` → `PROCESSING` (ACID Commit) → `DELIVERED` (5-Goroutine Outbox Worker Pool)**.
3. Open **Ledger History** to inspect immutable paired `DEBIT` / `CREDIT` rows (`Balance Before → Balance Now`).
4. Open **Concurrency Lab** and launch a **10x Parallel Double-Spend Attack** (same `X-Idempotency-Key`) or **8x Burst Attack** to watch **Redis `SetNX` Idempotency (`409 Conflict`)** and **Fixed-Window Rate Limiting (`429 Too Many Requests`)** block duplicate transfers live.

---

## System Architecture & Cloud Infrastructure

```mermaid
flowchart LR
    UI["VaultFlow React + Tailwind UI\n(Served Same-Origin ./web/dist)"] -->|"JWT + X-Idempotency-Key"| MW["Go Middleware Pipeline\nRecoverPanic -> RequireAuth -> RateLimit -> Idempotency"]
    MW --> SVC["Wallet & Auth Services\n(Clean Architecture / Interfaces)"]
    SVC -->|"Ordered SELECT FOR UPDATE\n+ Double-Entry Ledger"| PG["PostgreSQL (Neon Frankfurt)\nusers | wallets | transactions | transfers | outbox_events"]
    SVC -->|"Cache-Aside | SetNX Locks\nRate Limit | JWT Blacklist"| RD["Serverless Redis TLS\n(Upstash Frankfurt)"]
    PG -->|"FOR UPDATE SKIP LOCKED\n(3s Poller)"| OB["5-Goroutine Bounded Outbox Worker Pool\n(Kafka Hash Partitioner / Cloud Bus)"]
    OB -->|"Status: PROCESSING -> DELIVERED"| PG
```

---

## Core Engineering Highlights

- **Deadlock-Free ACID Transfers (`storage/postgres.go`):** Executes peer-to-peer transfers inside a single PostgreSQL transaction using **ordered row-level locks (`SELECT ... FOR UPDATE`)** — always locking the smaller Wallet UUID first to eliminate circular deadlocks.
- **Immutable Double-Entry Kobo Ledger:** Stores all monetary values in integer minor units (**Kobo**, never `float64`) and records paired `DEBIT` and `CREDIT` rows with `balance_before` and `balance_now` audit trails.
- **Transactional Outbox + Bounded 5-Goroutine Worker Pool (`service/outbox_worker.go`):** Solves the **Dual-Write problem** by atomically committing wallet updates and `outbox_events` in PostgreSQL, then polling batches with `FOR UPDATE SKIP LOCKED` into a buffered directional channel (`chan<- model.OutboxEvents`) processed by 5 concurrent worker goroutines coordinated via `sync.WaitGroup`.
- **Redis Distributed Idempotency, Rate Limiting & JWT Revocation (`middleware/`):**
  - `ExtractIdempotencyKey`: Atomic Redis `SetNX` lock on `X-Idempotency-Key` (`409 Conflict` on replays).
  - `RateLimiterMiddleware`: Fixed-window Redis counter (`429 Too Many Requests`).
  - `RequireAuth`: HS256 JWT validation + Redis `blacklist:jwt:<jti>` check for instant server-side logout revocation.
  - `RecoverPanic`: Prevents unhandled panics from terminating the HTTP server.
- **Cache-Aside Read Scaling:** Caches hot wallet balances in Redis with explicit cache invalidation upon every credit/debit mutation.
- **3-Stage Multi-Stage Docker Deployment (`Dockerfile`):** Compiles the React/Vite bundle (`node:20-alpine`) and static Go binary (`golang:alpine`) into a minimal ~25MB `alpine:3.20` runtime image with zero CORS preflight overhead.

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Backend** | Go (`net/http`, `sync.WaitGroup`, Directional Channels), `pgx/v5`, `go-redis/v9`, `golang-jwt/jwt/v5`, `bcrypt`, `segmentio/kafka-go` |
| **Database & Cache** | PostgreSQL (Neon.tech), Serverless Redis over TLS `rediss://` (Upstash) |
| **Frontend** | React 18, Vite, Tailwind CSS, Lucide Icons (`web/`) |
| **Testing** | Table-driven unit tests (`t.Run`), Dependency Inversion mocks, `stretchr/testify`, Go Race Detector (`-race`) |
| **Deployment** | Multi-stage Docker (`Dockerfile`), Railway Cloud |

---

## API Reference

### Public Endpoints
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Service health probe (`{"status":"ok"}`) |
| `POST` | `/api/v1/auth/register` | Register user (`bcrypt`) & atomically create starter `₦50,000` NGN wallet |
| `POST` | `/api/v1/auth/login` | Authenticate user and issue signed HS256 JWT |

### Protected Endpoints (`Authorization: Bearer <token>`)
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/auth/me` | Fetch authenticated user profile & live wallet balance |
| `POST` | `/api/v1/auth/change-password` | Verify current password and update `bcrypt` hash |
| `POST` | `/api/v1/auth/logout` | Blacklist JWT `jti` in Redis for remaining TTL |
| `POST` | `/api/v1/wallet/fund` | Atomic sandbox wallet top-up + `CREDIT` ledger entry |
| `GET` | `/api/v1/wallets/lookup?email=...` | Verify recipient name & wallet before sending |
| `POST` | `/api/v1/transfer` | Execute ACID transfer *(Auth + Rate Limit + `X-Idempotency-Key`)* |
| `GET` | `/api/v1/transactions` | Fetch immutable Double-Entry ledger history |
| `GET` | `/api/v1/transfers` | List transfer settlement pipelines |
| `GET` | `/api/v1/transfers/{ref}` | Track live status (`INITIATED` → `PROCESSING` → `DELIVERED`) |

---

## Running Tests & Race Detector

All core business logic is decoupled behind repository and cache interfaces (Dependency Inversion) and verified with table-driven unit tests under Go's ThreadSanitizer Race Detector:

```bash
go test -v -race ./...
```

Verified suites in `service/wallet_service_test.go` (**5 suites, 14 sub-tests passing, 0 data races**):
- `TestWalletService_TransferFunds` (valid transfer + cache invalidation, zero amount, self-transfer block, duplicate reference idempotency, insufficient funds)
- `TestWalletService_GetWalletBalance` (valid cache-miss DB fetch, invalid wallet rejection)
- `TestWalletService_CreateWallet` (valid & invalid amounts)
- `TestWalletService_FundWallet` (valid funding, invalid amount, invalid user ID)
- `TestWalletService_LookUpRecipient` (verified recipient lookup, unknown email rejection)

---

## Local Development

### 1. Environment Variables
```env
PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/user_wallets?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_SECRET=dev-secret-change-in-prod
ALLOWED_ORIGINS=http://localhost:5173
KAFKA_BROKERS= # Optional: set localhost:9092 for local Docker Kafka
```

### 2. Run Backend & Frontend Locally
```bash
# Terminal 1 — Go API (auto-runs EnsureSchema on startup)
go run cmd/main.go

# Terminal 2 — React + Vite Dashboard
cd web && npm install && npm run dev
```

---

**Engineered by Musa Abdulhameed Lawal (`DecodeWorms`)** — Senior Go Backend Engineer.
