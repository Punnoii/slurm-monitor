# Slurm Monitor

Slurm Monitor is a one-shot Go service that reads the current queue and recent job history from a Slurm cluster, enriches the records with operational metrics, and publishes the result to Google Sheets. It keeps a small SQLite cursor so subsequent runs only need to rescan a short overlapping history window.

The production entrypoint is `./cmd/slurm-monitor`. The program runs one synchronization and exits; use cron, a systemd timer, or another scheduler when continuous updates are required.

## Architecture

```mermaid
flowchart LR
    Scheduler[cron / systemd timer] --> Monitor[slurm-monitor]
    Slurm[Slurm CLI<br/>squeue / scontrol / sacct] --> Monitor
    Monitor --> Queue[Google Sheets<br/>Queue]
    Monitor --> History[Google Sheets<br/>History]
    Monitor --> Status[Google Sheets<br/>Status]
    Monitor <--> State[(SQLite sync state)]
```

Each successful run performs these steps:

1. Read active jobs from `squeue` and job details from `scontrol`.
2. Replace the Go-owned columns in the Queue sheet.
3. Read the last successful history cursor from SQLite. The first run looks back 48 hours; later runs overlap the cursor by 10 minutes.
4. Read allocation history from `sacct`, calculate GPU-hours, and flag a `RUNNING` history record as stale when it is absent from the current queue.
5. Update or append History rows, update the Status timestamp, and save the new cursor only after every preceding operation succeeds.

## Requirements

- A Linux host with access to the target Slurm controller/accounting database
- `squeue`, `scontrol`, and `sacct` available in `PATH`
- Permission to view the intended users' queue and accounting records
- Go `1.26.5` or a compatible version declared by `go.mod`
- A Google Cloud service account with the Google Sheets API enabled
- A Google spreadsheet shared with the service-account email as an editor

The checked-in binary under `bin/` targets Linux x86-64. Build from source for a different operating system or architecture. The application is intended to run on a Slurm-capable Linux host, not directly on macOS.

## Google Sheets preparation

Create one spreadsheet containing three tabs. Their names are configurable; the examples below use `Queue`, `History`, and `Status`.

### Queue tab

Slurm Monitor owns these columns:

| Columns | Values |
| --- | --- |
| A-D | JobID, User, JobName, State |
| F | Reason |
| I-T | Elapsed, TimeLeft, GPU, CPU, RAM, RestartCnt, Requeue, PreemptEligibleTime, SubmitTime, StartTime, ProjectPath, QOS |

Columns E, G, and H are intentionally preserved for spreadsheet formulas. The service writes their headers as `WaitingTime`, `ProtectionRemaining`, and `PreemptEligible`, but does not generate the formulas below those headers.

### History tab

The service manages columns A-P:

```text
JobID, User, JobName, State, Start, End, Elapsed, CPU,
RAM, GPU, GPUHours, Stale, ExitCode, WorkDir, SubmitLine, Submit
```

Existing jobs are updated by JobID, new jobs are appended, and the rows are sorted by Submit time from newest to oldest when needed.

### Status tab

Cell `B5` receives the timestamp of the last synchronization that completed successfully. Format this cell as a date and time in Google Sheets.

## Configuration

Create the runtime directory and copy the example configuration:

```bash
mkdir -p .config
cp slurm-monitor.env.example .config/slurm-monitor.env
```

Place the downloaded service-account JSON file at the path configured by `GOOGLE_CREDENTIALS_PATH`. Never commit that JSON file.

The config file uses plain `KEY=value` lines:

| Key | Purpose |
| --- | --- |
| `GOOGLE_CREDENTIALS_PATH` | Path to the Google service-account JSON file |
| `GOOGLE_SPREADSHEET_ID` | ID between `/d/` and `/edit` in the spreadsheet URL |
| `GOOGLE_STATUS_SHEET` | Name of the status tab |
| `GOOGLE_QUEUE_SHEET` | Name of the current-queue tab |
| `GOOGLE_HISTORY_SHEET` | Name of the allocation-history tab |
| `STATE_DB_PATH` | Path to the local SQLite state database |

Relative paths are resolved from the process working directory. Running from the repository root is therefore the simplest setup.

## Build and run

Download dependencies and build the production command from the repository root:

```bash
go mod download
go build -o bin/slurm-monitor ./cmd/slurm-monitor
```

Confirm that Slurm is reachable before the first synchronization:

```bash
squeue -h
sacct --starttime today --noheader | head
```

Run one synchronization:

```bash
./bin/slurm-monitor
```

For development, run the canonical command directly:

```bash
go run ./cmd/slurm-monitor
```

Do not use `go run .` for the production synchronization entrypoint.

## Schedule recurring synchronization

The executable does not contain an internal loop. For a five-minute demo refresh, add a cron entry similar to this on the Slurm host:

```cron
*/5 * * * * cd /opt/slurm-monitor && PATH=/opt/slurm/bin:/usr/local/bin:/usr/bin:/bin ./bin/slurm-monitor >> .config/slurm-monitor.log 2>&1
```

Replace `/opt/slurm-monitor` and the Slurm binary path with the actual installation paths. The `cd` is required while the application uses the relative `.config/slurm-monitor.env` path.

Do not schedule overlapping runs. The SQLite state assumes one writer, and simultaneous Google Sheets updates can overwrite each other.

## Presentation walkthrough

1. Show the architecture diagram and explain that the monitor is a read-only Slurm collector with Google Sheets as its presentation layer.
2. Run `squeue -h` to show the source queue.
3. Run `./bin/slurm-monitor` from the project root.
4. Open the Queue tab and compare its JobID and State columns with `squeue`.
5. Open History to show GPU-hours and completed jobs.
6. Show the successful-sync timestamp in `Status!B5` and the SQLite cursor at `STATE_DB_PATH`.
7. Explain that the cursor moves only after Queue, History, and Status have all updated successfully.

Use a demonstration spreadsheet and non-sensitive cluster data when presenting outside the operations team.

## Troubleshooting

- **`open config file: no such file or directory`** — run from the repository root and create `.config/slurm-monitor.env` from the example.
- **`squeue`, `scontrol`, or `sacct` not found** — add the cluster's Slurm binary directory to `PATH`.
- **Slurm command returns permission errors** — run as an account allowed to view the requested queue and accounting data.
- **Google API returns 403** — enable the Sheets API and share the spreadsheet with the service-account email as an editor.
- **Google API returns a range error** — confirm that all configured tab names exist and match case exactly.
- **History repeats a short time range** — a 10-minute overlap is intentional; existing rows are updated by JobID.
- **The binary fails on macOS or ARM** — rebuild from source for the target host, or build and run it on the Linux Slurm node.

## Security and operational notes

- `.config/` is ignored because it may contain service-account credentials, the SQLite state database, and runtime logs.
- Treat usernames, job names, project paths, and submit commands as potentially sensitive cluster data.
- Give the service account access only to the intended spreadsheet.
- Do not publish service-account JSON, configuration files, real spreadsheet IDs, or production screenshots containing private workloads.
- Back up the spreadsheet and SQLite state before changing the sheet layout or deployment location.

