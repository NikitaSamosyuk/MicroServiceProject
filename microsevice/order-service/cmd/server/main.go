package main

import (
	"context"
	"errors"
	"log"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourname/order-service/internal/client"
	"github.com/yourname/order-service/internal/config"
	apihttp "github.com/yourname/order-service/internal/http"
	"github.com/yourname/order-service/internal/repository"
	"github.com/yourname/order-service/internal/service"
)

func main() {
	cfg := config.Load()

	repo, err := repository.NewSQLite(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to init repository: %v", err)
	}
	defer repo.Close()

	if err := repo.Migrate(); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	tvClient := client.NewTVClient(cfg.TVServiceURL, cfg.TVServiceKey)
	svc := service.NewOrderService(repo, tvClient)
	router := apihttp.NewRouter(svc, cfg.APIKey, cfg.RateLimit)

	srv := &stdhttp.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("order-service listening on %s (tv-service: %s)", cfg.Addr, cfg.TVServiceURL)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("order-service stopped")
}
