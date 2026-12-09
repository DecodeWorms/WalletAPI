package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	DbUrl         string
	RedisUrl      string
	Port          string
	JwtSecret     string
	AllowedOrigin string
	KafkaBrokers  string
}

func NewConfig() Config {
	// Load env variables for use
	if err := godotenv.Load(); err != nil {
		log.Println("error loading system environment variables(Cloud or Local)")
	}
	// Load redis config value for redis instance
	redisUrl := getEnvOrDefault("REDIS_URL", "redis://localhost:6379")

	// Load database url value for Config value for database instance
	databaseUrl := getEnvOrDefault("DATABASE_URL", "postgres://abdulhmeed:tradia@localhost:5432/user_wallets?sslmode=disable")

	// Load System port value for system operation
	port := getEnvOrDefault("PORT", "8080")

	// Load jwt token for Config value for jwt mechanism
	jwtToken := getEnvOrDefault("JWT_SECRET", "dev-secret-change-in-prod")

	// Load Config value for allowed origin
	allowedOrigin := getEnvOrDefault("ALLOWED_ORIGINS", "http://localhost:5173")

	// Load Kafka config value for kafka instance
	kafkaUrl := getEnvOrDefault("KAFKA_BROKERS", "")

	return Config{
		DbUrl:         databaseUrl,
		RedisUrl:      redisUrl,
		AllowedOrigin: allowedOrigin,
		JwtSecret:     jwtToken,
		Port:          port,
		KafkaBrokers:  kafkaUrl,
	}
}

func getEnvOrDefault(key, fallback string) string {
	result := os.Getenv(key)
	if result == "" {
		return fallback
	}
	return result
}
