package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	GoogleCredentialsPath string
	GoogleSpreadsheetID   string
	GoogleStatusSheet     string
	GoogleQueueSheet      string
	GoogleHistorySheet    string
	StateDBPath           string
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config file: %w", err)
	}
	defer file.Close()

	values := make(map[string]string)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	cfg := Config{
		GoogleCredentialsPath: values["GOOGLE_CREDENTIALS_PATH"],
		GoogleSpreadsheetID:   values["GOOGLE_SPREADSHEET_ID"],
		GoogleStatusSheet:     values["GOOGLE_STATUS_SHEET"],
		GoogleQueueSheet:      values["GOOGLE_QUEUE_SHEET"],
		GoogleHistorySheet:    values["GOOGLE_HISTORY_SHEET"],
		StateDBPath:           values["STATE_DB_PATH"],
	}

	if cfg.GoogleCredentialsPath == "" {
		return Config{}, fmt.Errorf("GOOGLE_CREDENTIALS_PATH is required")
	}

	if cfg.GoogleSpreadsheetID == "" {
		return Config{}, fmt.Errorf("GOOGLE_SPREADSHEET_ID is required")
	}

	if cfg.GoogleStatusSheet == "" {
		return Config{}, fmt.Errorf("GOOGLE_STATUS_SHEET is required")
	}

	if cfg.GoogleQueueSheet == "" {
		return Config{}, fmt.Errorf("GOOGLE_QUEUE_SHEET is required")
	}

	if cfg.GoogleHistorySheet == "" {
		return Config{}, fmt.Errorf("GOOGLE_HISTORY_SHEET is required")
	}

	if cfg.StateDBPath == "" {
		return Config{}, fmt.Errorf("STATE_DB_PATH is required")
	}

	return cfg, nil
}
