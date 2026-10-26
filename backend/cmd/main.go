package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Elliot727/pip-backend/internal/api"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
)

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

	store := game.NewStore(database)
	srv := api.New(store)
	fmt.Printf("pip backend listening on %s\n", addr)
	fmt.Printf("game database: %s (override with PIP_DB)\n", dbPath())
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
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
