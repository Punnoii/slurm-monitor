package model

type HistoryJob struct {
	JobID          string
	User           string
	JobName        string
	State          string
	Start          string
	End            string
	Elapsed        string
	ElapsedSeconds int64
	CPUs           int
	Memory         string
	GPUs           int
	ExitCode       string
	WorkDir        string
	Submit         string
	SubmitLine     string
	Stale          bool
	GPUHours       float64
}
