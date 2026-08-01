package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

func SaveBMP(dir, filename string, data []byte) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("attachments dir not configured")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
