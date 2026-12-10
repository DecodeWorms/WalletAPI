package main

import (
	"context"
	"github.com/redis/go-redis/v9"
	"github.com/rs/cors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"wallet-api/config"
	"wallet-api/handler"
	"wallet-api/middleware"
	"wallet-api/service"
	"wallet-api/storage"
)

func main() {
	// Load the system configuration
	cfg := config.NewConfig()
	// Set context to be default
	ctx := context.Background()
	// Connecting to Postgres Database
	dataStorage, err := storage.NewPostgresStore(ctx, cfg.DbUrl)
	if err != nil {
		log.Fatalf("error connecting to database %v", err)
	}

	// Connect to redis client
	opt, err := redis.ParseURL(cfg.RedisUrl)
	if err != nil {
		log.Fatalf("error redis url %v", err)
	}
	red := redis.NewClient(opt)
	CacheStore := storage.NewCacStorage(red)

	// Initialize the rate limiter so that it be able to intercept the requests
	rateLimiter := middleware.RateLimiterMiddleware(CacheStore)
	// Initialize the Idempotency key extraction
	extractIdempotency := middleware.ExtractIdempotencyKey(CacheStore)
	// Initialize the wallet service
	walletService := service.NewWalletService(dataStorage, CacheStore)
	// Initialize the wallet handler
	walletHandler := handler.NewWalletHandler(walletService)

	// Initialize auth service
	authService := service.NewAuthService(dataStorage, CacheStore, cfg.JwtSecret)
	// Initialize auth handler
	authHandler := handler.NewAuthHandler(authService)

	requireAuth := middleware.RequireAuth(cfg.JwtSecret, CacheStore)

	// Initialize Outbox Worker(publisher)
	brokers := strings.Split(cfg.KafkaBrokers, ",")
	if len(brokers) != 0 {
		outboxService := service.NewOutboxWorker(dataStorage, brokers)
		go outboxService.Start(ctx)
	} else {
		log.Println("broker addresses are empty")
	}
	// Initialize the consumer group
	consumerService := service.NewConsumer(brokers)
	if cfg.KafkaBrokers != "" {
		go consumerService.Start(ctx)
	}

	// A server that intercepts FE calls
	router := http.NewServeMux()

	// Transfer chain: requireAuth FIRST so rateLimiter gets userID from context!
	finalHandler := requireAuth(rateLimiter(extractIdempotency(http.HandlerFunc(walletHandler.HandleTransfer))))

	protect := func(fn http.HandlerFunc) http.Handler {
		return requireAuth(fn)
	}
	// Health check (for Render / Koyeb)
	router.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// List the public API(s) and the handler
	router.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	router.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	router.Handle("POST /api/v1/transfer", finalHandler)
	router.HandleFunc("POST /api/v1/wallet", walletHandler.Wallet)
	router.HandleFunc("GET /api/v1/wallet", walletHandler.UserWallet)

	// Protected routes (JWT + Redis Logout Blacklist!)
	router.Handle("GET /api/v1/auth/me", protect(authHandler.Me))
	router.Handle("POST /api/v1/auth/change-password", protect(authHandler.ChangePassword))
	router.Handle("POST /api/v1/auth/logout", protect(authHandler.Logout))
	router.Handle("POST /api/v1/wallet/fund", protect(walletHandler.FundWallet))
	router.Handle("GET /api/v1/wallets/lookup", protect(walletHandler.LookUpRecipient))
	router.Handle("GET /api/v1/transactions", protect(walletHandler.TransactionHistory))
	router.Handle("GET /api/v1/transfers", protect(walletHandler.ListTransfer))
	router.Handle("GET /api/v1/transfers/{ref}", protect(walletHandler.TrackTransfer))

	// Serve built VaultFlow React Dashboard (./web/dist) on the same domain
	staticDir := "./web/dist"
	fileServer := http.FileServer(http.Dir(staticDir))
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(staticDir + r.URL.Path); os.IsNotExist(err) {
			http.ServeFile(w, r, staticDir+"/index.html")
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	// Config CORS so that the browser allows FE application request
	c := cors.New(cors.Options{
		AllowedOrigins: strings.Split(cfg.AllowedOrigin, ","),
		AllowedHeaders: []string{"Authorization", "Content-Type", "X-Idempotency-Key"},
		AllowedMethods: []string{
			"GET", "POST", "PATCH", "PUT", "OPTIONS"},
		AllowCredentials: true,
		MaxAge:           30,
	})
	// Bind mux router to the CORS
	httpHandler := middleware.RecoverPanic(c.Handler(router))

	// Config server settings
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      httpHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	log.Printf("Server starting on http://localhost%s\n", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}

}
