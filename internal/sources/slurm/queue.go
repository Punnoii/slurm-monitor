package slurm

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"slurm-monitor/internal/model"
)

type QueueSource struct{}

type jobDetails struct {
	PreemptEligibleTime string
	Requeue             bool
	Restarts            int
}

func NewQueueSource() *QueueSource {
	return &QueueSource{}
}

func (s *QueueSource) GetJobs() ([]model.Job, error) {
	output, err := exec.Command(
		"squeue",
		"-h",
		"-o",
		"%i|%u|%j|%T|%C|%m|%b|%M|%L|%R|%a|%q|%V|%S|%Z",
	).Output()
	if err != nil {
		return nil, fmt.Errorf("run squeue: %w", err)
	}

	raw := strings.TrimSpace(string(output))

	if raw == "" {
		return []model.Job{}, nil
	}

	details, err := getAllJobDetails()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(raw, "\n")
	jobs := make([]model.Job, 0, len(lines))

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fields := strings.Split(line, "|")

		if len(fields) != 15 {
			return nil, fmt.Errorf(
				"unexpected squeue output (%d fields): %q",
				len(fields),
				line,
			)
		}

		jobID := strings.TrimSpace(fields[0])
		detail := details[jobID]

		jobs = append(jobs, model.Job{
			JobID:   jobID,
			User:    strings.TrimSpace(fields[1]),
			JobName: strings.TrimSpace(fields[2]),
			State:   strings.TrimSpace(fields[3]),

			CPUs:   strings.TrimSpace(fields[4]),
			Memory: strings.TrimSpace(fields[5]),
			GPU:    strings.TrimSpace(fields[6]),

			Elapsed:  strings.TrimSpace(fields[7]),
			TimeLeft: strings.TrimSpace(fields[8]),
			Reason:   strings.TrimSpace(fields[9]),

			Account: strings.TrimSpace(fields[10]),
			QOS:     strings.TrimSpace(fields[11]),

			SubmitTime: strings.TrimSpace(fields[12]),
			StartTime:  strings.TrimSpace(fields[13]),

			ProjectPath: strings.TrimSpace(fields[14]),

			RestartCnt: detail.Restarts,
			Requeue:    detail.Requeue,

			PreemptEligibleTime: detail.PreemptEligibleTime,
		})
	}

	return jobs, nil
}

func getAllJobDetails() (map[string]jobDetails, error) {
	output, err := exec.Command(
		"scontrol",
		"show",
		"job",
	).Output()
	if err != nil {
		return nil, fmt.Errorf("run scontrol show job: %w", err)
	}

	result := make(map[string]jobDetails)

	var currentJobID string

	for _, field := range strings.Fields(string(output)) {
		if strings.HasPrefix(field, "JobId=") {
			currentJobID = strings.TrimPrefix(field, "JobId=")

			if _, exists := result[currentJobID]; !exists {
				result[currentJobID] = jobDetails{}
			}

			continue
		}

		if currentJobID == "" {
			continue
		}

		detail := result[currentJobID]

		switch {
		case strings.HasPrefix(field, "PreemptEligibleTime="):
			detail.PreemptEligibleTime =
				strings.TrimPrefix(field, "PreemptEligibleTime=")

		case strings.HasPrefix(field, "Requeue="):
			value := strings.TrimPrefix(field, "Requeue=")
			detail.Requeue = value == "1"

		case strings.HasPrefix(field, "Restarts="):
			value := strings.TrimPrefix(field, "Restarts=")

			count, err := strconv.Atoi(value)
			if err == nil {
				detail.Restarts = count
			}
		}

		result[currentJobID] = detail
	}

	return result, nil
}
