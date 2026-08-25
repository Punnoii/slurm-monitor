package model

type Job struct {
	JobID   string
	User    string
	JobName string
	Account string
	QOS     string
	State   string

	CPUs   string
	Memory string
	GPU    string

	SubmitTime string
	StartTime  string
	Elapsed    string
	TimeLeft   string

	RestartCnt int
	Requeue    bool

	PreemptEligibleTime string

	Reason      string
	ProjectPath string
}
