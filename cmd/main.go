package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DedMoroz38/test-wallet-service/internal/httpapi"
	"github.com/DedMoroz38/test-wallet-service/internal/repository"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
	"github.com/DedMoroz38/test-wallet-service/internal/worker"
)

func main() {
	cfg := configFromEnv()

	ctx := context.Background()

	pool, err := connectWithRetry(ctx, cfg.DatabaseURL, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := repository.RunMigrations(ctx, pool); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	w := worker.New(256)
	w.Start()

	repo := repository.New(pool)
	svc := service.New(repo, w)
	api := httpapi.New(cfg.Token, svc)

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      withTimeout(10*time.Second, api),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown: %v", err)
	}

	w.Stop()
	w.Wait()

	log.Println("bye")
}

type config struct {
	DatabaseURL string
	Token       string
	Addr        string
}

func configFromEnv() config {
	env := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	return config{
		DatabaseURL: env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/wallet?sslmode=disable"),
		Token:       env("API_TOKEN", "secret"),
		Addr:        env("ADDR", ":8080"),
	}
}
