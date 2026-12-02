package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	RedisAddr     string
	ListenAddr    string
	FlushInterval time.Duration
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	flush := 30 * time.Second
	if v := os.Getenv("FLUSH_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatalf("invalid FLUSH_INTERVAL %q: %v", v, err)
		}
		flush = d
	}

	// Vercel assigns the listening port through PORT; LISTEN_ADDR keeps working
	// for local runs and Docker.
	listen := os.Getenv("LISTEN_ADDR")
	if port := os.Getenv("PORT"); port != "" {
		listen = ":" + port
	}
	if listen == "" {
		listen = ":8080"
	}

	// REDIS_URL wins over REDIS_ADDR so a full connection string can be passed
	// through from the deployment environment (Upstash and friends).
	redisAddr := os.Getenv("REDIS_ADDR")
	if url := os.Getenv("REDIS_URL"); url != "" {
		redisAddr = url
	}
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	return &Config{
		DatabaseURL:   dbURL,
		RedisAddr:     redisAddr,
		ListenAddr:    listen,
		FlushInterval: flush,
	}
}
