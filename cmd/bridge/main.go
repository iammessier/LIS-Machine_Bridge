package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers"
	"github.com/iammessier/lis-machine-bridge/internal/bridge"
)

func main() {
	log.Println("Starting LIS Machine Bridge...")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mgr := bridge.NewManager(analyzers.DefaultConfigs())
	if err := mgr.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
