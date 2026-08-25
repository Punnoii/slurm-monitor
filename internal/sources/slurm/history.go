package slurm

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"slurm-monitor/internal/model"
)

type HistorySource struct{}

func NewHistorySource() *HistorySource {
	return &HistorySource{}
}

func (s *HistorySource) GetHistory(startTime time.Time) ([]model.HistoryJob, error) {

	startDate := startTime.Local().Format("2006-01-02T15:04:05")

	output, err := exec.Command(
		"sacct",
		"--allusers",
		"--allocations",
		"--starttime", startDate,
		"--parsable2",
		"--noheader",
		"--format=JobIDRaw,User,JobName,State,Start,End,Elapsed,ElapsedRaw,AllocCPUS,ReqMem,AllocTRES,ExitCode,WorkDir,Submit,SubmitLine",
	).Output()

	if err != nil {
		return nil, fmt.Errorf("run sacct: %w", err)
	}

	var jobs []model.HistoryJob

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// SplitN because SubmitLine itself may contain "|".
		fields := strings.SplitN(line, "|", 15)

		if len(fields) != 15 {
			return nil, fmt.Errorf(
				"unexpected sacct output: %q",
				line,
			)
		}

		elapsedSeconds, err := strconv.ParseInt(fields[7], 10, 64)
		if err != nil {
			elapsedSeconds = 0
		}

		cpus, err := strconv.Atoi(fields[8])
		if err != nil {
			cpus = 0
		}

		job := model.HistoryJob{
			JobID:          fields[0],
			User:           fields[1],
			JobName:        fields[2],
			State:          fields[3],
			Start:          fields[4],
			End:            fields[5],
			Elapsed:        fields[6],
			ElapsedSeconds: elapsedSeconds,
			CPUs:           cpus,
			Memory:         fields[9],
			GPUs:           parseGPUCount(fields[10]),
			ExitCode:       fields[11],
			WorkDir:        fields[12],
			Submit:         fields[13],
			SubmitLine:     fields[14],
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

func parseGPUCount(allocTRES string) int {
	total := 0

	for _, item := range strings.Split(allocTRES, ",") {
		key, value, found := strings.Cut(item, "=")
		if !found {
			continue
		}

		if !strings.HasPrefix(key, "gres/gpu") {
			continue
		}

		count, err := strconv.Atoi(value)
		if err != nil {
			continue
		}

		total += count
	}

	return total
}
