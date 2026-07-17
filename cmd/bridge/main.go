package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/bridge"
	"github.com/iammessier/lis-machine-bridge/internal/config"
	"github.com/iammessier/lis-machine-bridge/internal/db"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
	"github.com/iammessier/lis-machine-bridge/internal/store"
)

func main() {
	log.Println("Starting LIS Machine Bridge...")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(pool)

	st := store.New(pool)
	lisSvc := lis.NewService(st)

	mgr := bridge.NewManager(analyzers.DefaultConfigs(), lisSvc)
	if err := mgr.Run(ctx); err != nil {
		log.Fatal(err)
	}

}
