package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL    string
	LogRawHL7      bool
	AttachmentsDir string

	//Optional
	BS240EInstanceID int
	BC760InstanceID  int
}

func Load() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	cfg := Config{
		DatabaseURL:    dbURL,
		AttachmentsDir: os.Getenv("ATTACHMENTS_DIR"),
	}

	if v := os.Getenv("BRIDGE_LOG_RAW_HL7"); v == "true" || v == "1" {
		cfg.LogRawHL7 = true
	}

	if v := os.Getenv("BRIDGE_BS240E_INSTANCE_ID"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("BRIDGE_BS240E_INSTANCE_ID: %w", err)
		}
		cfg.BS240EInstanceID = id
	}

	if v := os.Getenv("BRIDGE_BC760_INSTANCE_ID"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("BRIDGE_BC760_INSTANCE_ID: %w", err)
		}
		cfg.BC760InstanceID = id
	}

	return cfg, nil
}
