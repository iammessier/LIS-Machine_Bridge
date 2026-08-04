package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iammessier/lis-machine-bridge/internal/analyzers/h8"
	"github.com/iammessier/lis-machine-bridge/internal/config"
	"github.com/iammessier/lis-machine-bridge/internal/db"
	"github.com/iammessier/lis-machine-bridge/internal/lis"
	"github.com/iammessier/lis-machine-bridge/internal/store"
)

// H8 worker: watches SpeedBio XPS exports on the PC that receives them,
// parses reports, writes results to LIS, converts XPS→PDF, and archives files.
// Run this separately from cmd/bridge (MLLP analyzers).
func main() {
	log.Println("Starting H8 XPS worker...")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.H8InstanceID == 0 {
		log.Fatal("BRIDGE_H8_INSTANCE_ID is required")
	}
	if cfg.H8WatchDir == "" {
		log.Fatal("H8_WATCH_DIR is required (SpeedBio XPS export folder)")
	}
	if cfg.AttachmentsDir == "" {
		log.Println("warning: ATTACHMENTS_DIR empty — PDF attachments will be skipped")
	}

	if err := os.MkdirAll(cfg.H8WatchDir, 0o755); err != nil {
		log.Fatalf("H8_WATCH_DIR: %v", err)
	}

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(pool)

	lisSvc := lis.NewService(store.New(pool), cfg.AttachmentsDir)
	instanceID := cfg.H8InstanceID

	log.Printf("H8 instance_id=%d watch=%s attachments=%s",
		instanceID, cfg.H8WatchDir, cfg.AttachmentsDir)

	h8.WatchDir(ctx, cfg.H8WatchDir, 5*time.Second, func(ctx context.Context, report *h8.Report) error {
		id, already, err := lisSvc.IngestH8Report(ctx, instanceID, report)
		if err != nil {
			return err
		}
		if already {
			log.Printf("[H8] already processed control_id=%s message_id=%d", report.ControlID, id)
			return nil
		}
		log.Printf("[H8] ingested control_id=%s message_id=%d sample=%s",
			report.ControlID, id, report.SampleID)
		return nil
	})
}
