package main

import (
	"fmt"
	"os/exec"
	"strings"
)

type Job struct {
	JobID       string
	User        string
	JobName     string
	State       string
	CPUs        string
	Memory      string
	GPU         string
	ProjectPath string
	Elapsed     string
	Reason      string
}

func getWorkDir(jobID string) string {
	output, err := exec.Command("scontrol", "show", "job", jobID).Output()
	if err != nil {
		return ""
	}

	for _, field := range strings.Fields(string(output)) {
		if strings.HasPrefix(field, "WorkDir=") {
			return strings.TrimPrefix(field, "WorkDir=")
		}
	}

	return ""
}

func main() {
	output, err := exec.Command(
		"squeue",
		"-h",
		"-o",
		"%i|%u|%j|%T|%C|%m|%b|%M|%R",
	).Output()

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	var jobs []Job

	for _, line := range lines {
		if line == "" {
			continue
		}

		fields := strings.Split(line, "|")

		if len(fields) != 9 {
			fmt.Println("Invalid line:", line)
			continue
		}

		job := Job{
			JobID:   strings.TrimSpace(fields[0]),
			User:    strings.TrimSpace(fields[1]),
			JobName: strings.TrimSpace(fields[2]),
			State:   strings.TrimSpace(fields[3]),
			CPUs:    strings.TrimSpace(fields[4]),
			Memory:  strings.TrimSpace(fields[5]),
			GPU:     strings.TrimSpace(fields[6]),
			Elapsed: strings.TrimSpace(fields[7]),
			Reason:  strings.TrimSpace(fields[8]),
		}

		jobs = append(jobs, job)
	}

	for _, job := range jobs {
		fmt.Printf(
			"JobID=%s User=%s State=%s CPU=%s RAM=%s GPU=%s\n",
			job.JobID,
			job.User,
			job.State,
			job.CPUs,
			job.Memory,
			job.GPU,
		)
	}
}
