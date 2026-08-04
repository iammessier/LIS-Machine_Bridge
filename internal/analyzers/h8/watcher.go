package h8

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// IngestFunc processes one parsed XPS report.
type IngestFunc func(ctx context.Context, report *Report) error

// WatchDir polls dir for new .xps files, ingests them, then moves to processed/ or failed/.
func WatchDir(ctx context.Context, dir string, every time.Duration, ingest IngestFunc) {
	if every <= 0 {
		every = 5 * time.Second
	}
	processed := filepath.Join(dir, "processed")
	failed := filepath.Join(dir, "failed")
	_ = os.MkdirAll(processed, 0o755)
	_ = os.MkdirAll(failed, 0o755)

	log.Printf("[H8] watching %s every %s", dir, every)
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("[H8] watcher stopped")
			return
		case <-ticker.C:
			scanOnce(ctx, dir, processed, failed, ingest)
		}
	}
}

func scanOnce(ctx context.Context, dir, processed, failed string, ingest IngestFunc) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Printf("[H8] readdir: %v", err)
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".xps") {
			continue
		}
		src := filepath.Join(dir, e.Name())

		// Skip files still being written (size changing).
		if !fileStable(src, 500*time.Millisecond) {
			continue
		}

		report, err := ParseFile(src)
		if err != nil {
			log.Printf("[H8] parse %s: %v", src, err)
			_ = moveFile(src, filepath.Join(failed, e.Name()))
			continue
		}
		if err := ingest(ctx, report); err != nil {
			log.Printf("[H8] ingest %s: %v", src, err)
			_ = moveFile(src, filepath.Join(failed, e.Name()))
			continue
		}
		if err := moveFile(src, filepath.Join(processed, e.Name())); err != nil {
			log.Printf("[H8] archive %s: %v", src, err)
			continue
		}
		log.Printf("[H8] done %s → processed/", e.Name())
	}
}

func fileStable(path string, wait time.Duration) bool {
	info1, err := os.Stat(path)
	if err != nil {
		return false
	}
	time.Sleep(wait)
	info2, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info1.Size() == info2.Size() && info1.ModTime().Equal(info2.ModTime())
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// Cross-device rename fallback.
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	return os.Remove(src)
}
