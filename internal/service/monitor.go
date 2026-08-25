package service

import (
	"time"

	"slurm-monitor/internal/model"
)

const (
	bootstrapLookback = 48 * time.Hour
	safetyOverlap     = 10 * time.Minute
)

type JobSource interface {
	GetJobs() ([]model.Job, error)
}

type HistorySource interface {
	GetHistory(startTime time.Time) ([]model.HistoryJob, error)
}

type SyncState interface {
	GetLastHistorySync() (time.Time, bool, error)
	SetLastHistorySync(time.Time) error
}

type MonitorSink interface {
	WriteQueue([]model.Job) error
	WriteHistory([]model.HistoryJob) error
	WriteStatus(time.Time) error
}

type Monitor struct {
	jobSource     JobSource
	historySource HistorySource
	state         SyncState
	sink          MonitorSink
}

func NewMonitor(
	jobSource JobSource,
	historySource HistorySource,
	state SyncState,
	sink MonitorSink,
) *Monitor {
	return &Monitor{
		jobSource:     jobSource,
		historySource: historySource,
		state:         state,
		sink:          sink,
	}
}

func (m *Monitor) RunOnce() error {
	// Capture this BEFORE synchronization starts.
	// We only save it after the whole sync succeeds.
	syncTime := time.Now()

	currentJobs, err := m.jobSource.GetJobs()
	if err != nil {
		return err
	}

	if err := m.sink.WriteQueue(currentJobs); err != nil {
		return err
	}

	lastSync, exists, err := m.state.GetLastHistorySync()
	if err != nil {
		return err
	}

	var startTime time.Time

	if exists {
		startTime = lastSync.Add(-safetyOverlap)
	} else {
		// Only the first synchronization uses a 48-hour bootstrap.
		startTime = syncTime.Add(-bootstrapLookback)
	}

	history, err := m.historySource.GetHistory(startTime)
	if err != nil {
		return err
	}

	history = EnrichHistory(history, currentJobs)

	if err := m.sink.WriteHistory(history); err != nil {
		return err
	}

	// Update the Status sheet only after Queue and History succeed.
	if err := m.sink.WriteStatus(syncTime); err != nil {
		return err
	}

	// Move the cursor only after everything above succeeds.
	if err := m.state.SetLastHistorySync(syncTime); err != nil {
		return err
	}

	return nil
}
