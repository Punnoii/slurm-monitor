package service

import "slurm-monitor/internal/model"

func EnrichHistory(
	history []model.HistoryJob,
	currentJobs []model.Job,
) []model.HistoryJob {

	activeJobs := make(map[string]bool)

	for _, job := range currentJobs {
		activeJobs[job.JobID] = true
	}

	for i := range history {
		job := &history[i]

		// sacct says RUNNING,
		// but the job no longer exists in squeue.
		if job.State == "RUNNING" && !activeJobs[job.JobID] {
			job.Stale = true
			continue
		}

		// Allocated GPU-hours.
		if job.GPUs > 0 {
			job.GPUHours =
				float64(job.GPUs) *
					float64(job.ElapsedSeconds) /
					3600
		}
	}

	return history
}
