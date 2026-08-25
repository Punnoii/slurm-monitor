package googlesheets

import (
	"context"
	"fmt"
	"math"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"

	"slurm-monitor/internal/model"
)

type Writer struct {
	service       *sheets.Service
	spreadsheetID string
	statusSheet   string
	queueSheet    string
	historySheet  string
}

func NewWriter(
	credentialsPath string,
	spreadsheetID string,
	queueSheet string,
	historySheet string,
	statusSheet string,
) (*Writer, error) {
	ctx := context.Background()

	service, err := sheets.NewService(
		ctx,
		option.WithCredentialsFile(credentialsPath),
	)
	if err != nil {
		return nil, fmt.Errorf("create Google Sheets service: %w", err)
	}

	return &Writer{
		service:       service,
		spreadsheetID: spreadsheetID,
		queueSheet:    queueSheet,
		historySheet:  historySheet,
		statusSheet:   statusSheet,
	}, nil
}

func (w *Writer) WriteStatus(syncTime time.Time) error {
	jst := time.FixedZone("JST", 9*60*60)
	localTime := syncTime.In(jst)

	epoch := time.Date(1899, 12, 30, 0, 0, 0, 0, jst)
	serial := localTime.Sub(epoch).Hours() / 24

	_, err := w.service.Spreadsheets.Values.Update(
		w.spreadsheetID,
		w.statusSheet+"!B5",
		&sheets.ValueRange{
			Values: [][]interface{}{
				{serial},
			},
		},
	).ValueInputOption("RAW").Do()

	if err != nil {
		return fmt.Errorf("write Status last successful sync: %w", err)
	}

	return nil
}

func (w *Writer) WriteQueue(jobs []model.Job) error {
	mainValues := [][]interface{}{
		{
			"JobID",
			"User",
			"JobName",
			"State",
		},
	}

	reasonValues := [][]interface{}{
		{"Reason"},
	}

	detailValues := [][]interface{}{
		{
			"Elapsed",
			"TimeLeft",
			"GPU",
			"CPU",
			"RAM",
			"RestartCnt",
			"Requeue",
			"PreemptEligibleTime",
			"SubmitTime",
			"StartTime",
			"ProjectPath",
			"QOS",
		},
	}

	for _, job := range jobs {
		mainValues = append(mainValues, []interface{}{
			job.JobID,
			job.User,
			job.JobName,
			job.State,
		})

		reasonValues = append(reasonValues, []interface{}{
			job.Reason,
		})

		detailValues = append(detailValues, []interface{}{
			job.Elapsed,
			job.TimeLeft,
			job.GPU,
			job.CPUs,
			job.Memory,
			job.RestartCnt,
			job.Requeue,
			job.PreemptEligibleTime,
			job.SubmitTime,
			job.StartTime,
			job.ProjectPath,
			job.QOS,
		})
	}

	// Clear only columns owned by Go.
	// E, G, H contain Google Sheets formulas.
	_, err := w.service.Spreadsheets.Values.BatchClear(
		w.spreadsheetID,
		&sheets.BatchClearValuesRequest{
			Ranges: []string{
				w.queueSheet + "!A:D",
				w.queueSheet + "!F:F",
				w.queueSheet + "!I:T",
			},
		},
	).Do()
	if err != nil {
		return fmt.Errorf("clear Queue sheet: %w", err)
	}

	_, err = w.service.Spreadsheets.Values.BatchUpdate(
		w.spreadsheetID,
		&sheets.BatchUpdateValuesRequest{
			ValueInputOption: "RAW",
			Data: []*sheets.ValueRange{
				{
					Range:  w.queueSheet + "!A1:D",
					Values: mainValues,
				},
				{
					Range: w.queueSheet + "!E1",
					Values: [][]interface{}{
						{"WaitingTime"},
					},
				},
				{
					Range:  w.queueSheet + "!F1:F",
					Values: reasonValues,
				},
				{
					Range: w.queueSheet + "!G1:H1",
					Values: [][]interface{}{
						{
							"ProtectionRemaining",
							"PreemptEligible",
						},
					},
				},
				{
					Range:  w.queueSheet + "!I1:T",
					Values: detailValues,
				},
			},
		},
	).Do()
	if err != nil {
		return fmt.Errorf("write Queue sheet: %w", err)
	}

	return nil
}

func (w *Writer) WriteHistory(jobs []model.HistoryJob) error {
	// Read JobID and Submit columns in one API request.
	resp, err := w.service.Spreadsheets.Values.BatchGet(
		w.spreadsheetID,
	).
		Ranges(
			w.historySheet+"!A2:A",
			w.historySheet+"!P2:P",
		).
		Do()
	if err != nil {
		return fmt.Errorf("read History index: %w", err)
	}

	existingRows := make(map[string]int64)
	existingRowCount := 0

	if len(resp.ValueRanges) > 0 {
		jobIDRows := resp.ValueRanges[0].Values
		existingRowCount = len(jobIDRows)

		for i, row := range jobIDRows {
			if len(row) == 0 {
				continue
			}

			jobID := fmt.Sprint(row[0])
			existingRows[jobID] = int64(i + 2)
		}
	}

	// Determine whether History is already sorted newest -> oldest.
	needsSort := true

	if len(resp.ValueRanges) > 1 {
		needsSort = !submitTimesDescending(
			resp.ValueRanges[1].Values,
			existingRowCount,
		)
	}

	// Header + updates for existing jobs.
	updates := []*sheets.ValueRange{
		{
			Range: w.historySheet + "!A1:P1",
			Values: [][]interface{}{
				{
					"JobID",
					"User",
					"JobName",
					"State",
					"Start",
					"End",
					"Elapsed",
					"CPU",
					"RAM",
					"GPU",
					"GPUHours",
					"Stale",
					"ExitCode",
					"WorkDir",
					"SubmitLine",
					"Submit",
				},
			},
		},
	}

	newRows := make([][]interface{}, 0)

	for _, job := range jobs {
		row := []interface{}{
			job.JobID,
			job.User,
			job.JobName,
			job.State,
			job.Start,
			job.End,
			job.Elapsed,
			job.CPUs,
			job.Memory,
			job.GPUs,
			math.Round(job.GPUHours*100) / 100,
			job.Stale,
			job.ExitCode,
			job.WorkDir,
			job.SubmitLine,
			job.Submit,
		}

		if rowNumber, exists := existingRows[job.JobID]; exists {
			updates = append(
				updates,
				&sheets.ValueRange{
					Range: fmt.Sprintf(
						"%s!A%d:P%d",
						w.historySheet,
						rowNumber,
						rowNumber,
					),
					Values: [][]interface{}{row},
				},
			)

			continue
		}

		newRows = append(newRows, row)
	}

	// Update all existing jobs in one request.
	_, err = w.service.Spreadsheets.Values.BatchUpdate(
		w.spreadsheetID,
		&sheets.BatchUpdateValuesRequest{
			ValueInputOption: "RAW",
			Data:             updates,
		},
	).Do()
	if err != nil {
		return fmt.Errorf("batch update History: %w", err)
	}

	// Append all new jobs in one request.
	if len(newRows) > 0 {
		_, err = w.service.Spreadsheets.Values.Append(
			w.spreadsheetID,
			w.historySheet+"!A:P",
			&sheets.ValueRange{
				Values: newRows,
			},
		).
			ValueInputOption("RAW").
			InsertDataOption("INSERT_ROWS").
			Do()

		if err != nil {
			return fmt.Errorf("append History jobs: %w", err)
		}

		needsSort = true
	}

	// Sort only when needed.
	if needsSort && existingRowCount+len(newRows) > 1 {
		if err := w.sortHistoryNewestFirst(
			existingRowCount + len(newRows),
		); err != nil {
			return err
		}
	}

	return nil
}

func submitTimesDescending(
	rows [][]interface{},
	expectedRows int,
) bool {
	if len(rows) != expectedRows {
		return false
	}

	previous := ""

	for _, row := range rows {
		if len(row) == 0 {
			return false
		}

		current := fmt.Sprint(row[0])

		if current == "" || current == "Unknown" {
			return false
		}

		// Standard Slurm timestamp:
		// YYYY-MM-DDTHH:MM:SS
		//
		// For descending order:
		// previous must be >= current.
		if previous != "" && current > previous {
			return false
		}

		previous = current
	}

	return true
}

func (w *Writer) sortHistoryNewestFirst(
	dataRows int,
) error {
	spreadsheet, err := w.service.Spreadsheets.Get(
		w.spreadsheetID,
	).Do()
	if err != nil {
		return fmt.Errorf("get spreadsheet metadata: %w", err)
	}

	var sheetID int64
	found := false

	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties != nil &&
			sheet.Properties.Title == w.historySheet {

			sheetID = sheet.Properties.SheetId
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf(
			"History sheet %q not found",
			w.historySheet,
		)
	}

	_, err = w.service.Spreadsheets.BatchUpdate(
		w.spreadsheetID,
		&sheets.BatchUpdateSpreadsheetRequest{
			Requests: []*sheets.Request{
				{
					SortRange: &sheets.SortRangeRequest{
						Range: &sheets.GridRange{
							SheetId:          sheetID,
							StartRowIndex:    1,
							EndRowIndex:      int64(dataRows + 1),
							StartColumnIndex: 0,
							EndColumnIndex:   16,
						},
						SortSpecs: []*sheets.SortSpec{
							{
								// Column P = Submit
								// zero-based: P = 15
								DimensionIndex: 15,
								SortOrder:      "DESCENDING",
							},
						},
					},
				},
			},
		},
	).Do()

	if err != nil {
		return fmt.Errorf(
			"sort History newest first: %w",
			err,
		)
	}

	return nil
}
