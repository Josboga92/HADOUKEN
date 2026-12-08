package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"agente-hadoken/backend/internal/config"
	"agente-hadoken/backend/internal/httpapi"
	"agente-hadoken/backend/internal/market"
	"agente-hadoken/backend/internal/security"
	"agente-hadoken/backend/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	store, err := storage.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	auth, err := security.New(cfg.User, cfg.Password, cfg.CookieSecure, store)
	if err != nil {
		log.Fatal(err)
	}

	syncer := market.NewSyncer(store, cfg)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	syncer.Start(ctx)

	server := &http.Server{
		Addr:              cfg.BindAddress,
		Handler:           httpapi.New(store, auth, syncer, cfg.AllowSignup),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("server shutdown: %v", err)
		}
	}()

	log.Printf("Agente Hadoken escuchando en %s", cfg.BindAddress)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
