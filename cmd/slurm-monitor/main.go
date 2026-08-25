package main

import (
	"log"

	"slurm-monitor/internal/config"
	"slurm-monitor/internal/service"
	"slurm-monitor/internal/sinks/googlesheets"
	"slurm-monitor/internal/sources/slurm"
	"slurm-monitor/internal/state/sqlite"
)

func main() {
	cfg, err := config.Load(".config/slurm-monitor.env")
	if err != nil {
		log.Fatal(err)
	}

	stateStore, err := sqlite.New(cfg.StateDBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer stateStore.Close()

	slurmSource := slurm.NewQueueSource()
	historySource := slurm.NewHistorySource()

	sheetWriter, err := googlesheets.NewWriter(
		cfg.GoogleCredentialsPath,
		cfg.GoogleSpreadsheetID,
		cfg.GoogleQueueSheet,
		cfg.GoogleHistorySheet,
		cfg.GoogleStatusSheet,
	)

	if err != nil {
		log.Fatal(err)
	}

	monitor := service.NewMonitor(
		slurmSource,
		historySource,
		stateStore,
		sheetWriter,
	)

	if err := monitor.RunOnce(); err != nil {
		log.Fatal(err)
	}
}
