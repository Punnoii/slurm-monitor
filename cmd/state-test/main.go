package main

import (
	"fmt"
	"log"
	"time"

	"slurm-monitor/internal/state/sqlite"
)

func main() {
	store, err := sqlite.New(".config/slurm-monitor.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	lastSync, exists, err := store.GetLastHistorySync()
	if err != nil {
		log.Fatal(err)
	}

	if exists {
		fmt.Println("Existing last sync:", lastSync)
	} else {
		fmt.Println("No last sync stored yet")
	}

	now := time.Now()

	if err := store.SetLastHistorySync(now); err != nil {
		log.Fatal(err)
	}

	saved, exists, err := store.GetLastHistorySync()
	if err != nil {
		log.Fatal(err)
	}

	if !exists {
		log.Fatal("last sync was not saved")
	}

	fmt.Println("Saved last sync:", saved)
}
