package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"url-shotner/internal/config"
	"url-shotner/internal/handler"
	"url-shotner/internal/migrations"
	"url-shotner/internal/service"
	"url-shotner/internal/store"
	"url-shotner/internal/worker"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("error connecting to database: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("unable to ping database: %v", err)
	}
	if err := migrate(ctx, pool); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// A full rediss:// URL (Upstash and other managed Redis) carries its own TLS
	// settings; parse it instead of treating it as a bare host:port.
	redisOpts := &redis.Options{Addr: cfg.RedisAddr}
	if strings.HasPrefix(cfg.RedisAddr, "redis://") || strings.HasPrefix(cfg.RedisAddr, "rediss://") {
		if parsed, parseErr := redis.ParseURL(cfg.RedisAddr); parseErr == nil {
			redisOpts = parsed
		} else {
			log.Printf("ignoring REDIS_URL parse failure: %v", parseErr)
		}
	}
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("unable to ping redis: %v", err)
	}

	repo := store.NewURLRepo(pool)
	cache := store.NewCache(rdb)
	svc := service.New(repo, cache)

	flusher := worker.New(repo, cache)
	go flusher.Run(ctx, cfg.FlushInterval)

	srv := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: handler.New(svc, cache, pool, rdb).Routes(),
	}
	go func() {
		log.Printf("listening on %s", cfg.ListenAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	// final flush: short version of the graceful drain
	flushCtx, flushCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer flushCancel()
	if err := flusher.FlushOnce(flushCtx); err != nil {
		log.Printf("final flush failed: %v", err)
	}
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	var err error
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, migrations.SQL)
	return err
}
