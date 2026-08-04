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

func applyInstanceIDs(configs []analyzers.Config, cfg config.Config) []analyzers.Config {
	out := make([]analyzers.Config, len(configs))
	copy(out, configs)

	for i := range out {
		switch out[i].Type {
		case analyzers.BS240E:
			out[i].InstanceID = cfg.BS240EInstanceID

		case analyzers.BC760:
			out[i].InstanceID = cfg.BC760InstanceID

		case analyzers.BS600M:
			out[i].InstanceID = cfg.BS600MInstanceID
		}

	}
	return out
}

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
	lisSvc := lis.NewService(st, cfg.AttachmentsDir)

	configs := applyInstanceIDs(analyzers.DefaultConfigs(), cfg)

	for _, c := range configs {
		if c.InstanceID == 0 {
			log.Fatalf("instance Id not set for %s (check BRIDGE_*INSTANCE_ID env vars)", c.Name)
		}
	}

	mgr := bridge.NewManager(configs, lisSvc, st)
	if err := mgr.Run(ctx); err != nil {
		log.Fatal(err)
	}

}
