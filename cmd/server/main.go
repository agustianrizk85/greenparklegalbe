// Command server starts the Legal & Perizinan (legalpermit) control tower API.
//
// It wires the layers together — repository -> service -> HTTP transport — and
// runs an HTTP server with graceful shutdown.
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

	"greenpark/legalpermit/internal/auth"
	"greenpark/legalpermit/internal/config"
	"greenpark/legalpermit/internal/repository"
	"greenpark/legalpermit/internal/service"
	httptransport "greenpark/legalpermit/internal/transport/http"
)

func main() {
	cfg := config.Load()

	// Dependency wiring (composition root). Storage backend is env-driven:
	// PostgreSQL when LEGAL_DATABASE_URL is set, otherwise in-memory.
	var repo repository.Store
	freshStore := true // in-memory always starts empty
	if dsn := os.Getenv("LEGAL_DATABASE_URL"); dsn != "" {
		pg, err := repository.NewPersistent(dsn)
		if err != nil {
			log.Fatalf("legalpermit: postgres: %v", err)
		}
		defer func() { _ = pg.Close() }()
		repo = pg
		freshStore = pg.Fresh()
		log.Println("legalpermit: using PostgreSQL store")
	} else {
		repo = repository.NewMemory()
		log.Println("legalpermit: using in-memory store")
	}
	sessions := auth.NewSessionStore(12 * time.Hour)
	svc := service.New(repo, sessions)
	handler := httptransport.NewHandler(svc)
	router := httptransport.NewRouter(handler, cfg.AllowOrigin)

	// Populate sample data on first run only (persistent stores keep prior
	// data). Disable with LEGAL_SEED_DEMO=false.
	if cfg.SeedDemo && freshStore {
		svc.SeedDemoSystem()
		log.Println("legalpermit: seeded sample data (set LEGAL_SEED_DEMO=false to disable)")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Run the server in a goroutine so main can wait for shutdown signals.
	go func() {
		log.Printf("legalpermit API listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("legalpermit: server error: %v", err)
		}
	}()

	// Wait for an interrupt signal for graceful shutdown.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("legalpermit: shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("legalpermit: graceful shutdown failed: %v", err)
	}
	log.Println("legalpermit: stopped")
}
