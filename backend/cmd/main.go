package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/rating"
)

// version is set at build time with -ldflags "-X main.version=…". Default is dev.
var version = "dev"

func main() {
	addr := ":8080"
	if v := os.Getenv("PORT"); v != "" {
		addr = ":" + v
	}

	database, err := db.Open(os.Getenv("PIP_DB"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if n, err := rating.ApplyInactivity(database, time.Now()); err != nil {
		log.Fatalf("glicko inactivity: %v", err)
	} else if n > 0 {
		fmt.Printf("glicko inactivity: aged %d idle rating(s)\n", n)
	}

	store := game.NewStore(database)
	api.Version = version
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for range t.C {
			store.Sweep()
		}
	}()
	httpSrv := newHTTPServer(addr, api.New(store).Handler())
	fmt.Printf("pip backend listening on %s\n", addr)
	fmt.Printf("game database: %s (override with PIP_DB)\n", dbPath())

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	case sig := <-sigCh:
		log.Printf("shutting down (%s)", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Fatalf("shutdown: %v", err)
		}
	}
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		// Spectator games can outlast a short write deadline; two minutes
		// still bounds a hung handler.
		WriteTimeout: 2 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}
}

func dbPath() string {
	if v := os.Getenv("PIP_DB"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "pip.db"
	}
	return home + "/.pip/pip.db"
}
