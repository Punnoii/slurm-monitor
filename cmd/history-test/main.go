package main

import (
	"fmt"
	"log"
	"time"

	"slurm-monitor/internal/service"
	"slurm-monitor/internal/sources/slurm"
)

func main() {
	historySource := slurm.NewHistorySource()
	queueSource := slurm.NewQueueSource()

	history, err := historySource.GetHistory(
		time.Now().Add(-48 * time.Hour),
	)
	if err != nil {
		log.Fatal(err)
	}

	currentJobs, err := queueSource.GetJobs()
	if err != nil {
		log.Fatal(err)
	}

	history = service.EnrichHistory(
		history,
		currentJobs,
	)

	for _, job := range history {
		fmt.Printf(
			"JobID=%s User=%s JobName=%s State=%s GPU=%d GPUHours=%.2f Stale=%t Path=%s\n",
			job.JobID,
			job.User,
			job.JobName,
			job.State,
			job.GPUs,
			job.GPUHours,
			job.Stale,
			job.WorkDir,
		)
	}
}
