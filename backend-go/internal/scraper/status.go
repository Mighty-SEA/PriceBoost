package scraper

import (
	"sync"
	"time"
)

// ScraperJobStatus holds in-memory status of the active scraping task
type ScraperJobStatus struct {
	Status       string    `json:"status"`        // "idle", "running", "completed", "failed"
	Keyword      string    `json:"keyword"`       // Search keyword (if stage 1)
	Total        int       `json:"total"`         // Total products to process
	Current      int       `json:"current"`       // Current progress
	CurrentName  string    `json:"current_name"`  // Current product name being processed
	Logs         []string  `json:"logs"`          // Last 15 log lines (FIFO)
	ErrorMessage string    `json:"error_message"` // Error message if failed
	UpdatedAt    time.Time `json:"updated_at"`
}

var (
	ActiveJobStatus = &ScraperJobStatus{
		Status: "idle",
		Logs:   make([]string, 0),
	}
	statusMu sync.Mutex
)

// ResetStatus initializes/resets the status tracker for a new scrape job
func ResetStatus(status, keyword string, total int) {
	statusMu.Lock()
	defer statusMu.Unlock()

	ActiveJobStatus.Status = status
	ActiveJobStatus.Keyword = keyword
	ActiveJobStatus.Total = total
	ActiveJobStatus.Current = 0
	ActiveJobStatus.CurrentName = ""
	ActiveJobStatus.Logs = make([]string, 0)
	ActiveJobStatus.ErrorMessage = ""
	ActiveJobStatus.UpdatedAt = time.Now()
}

// UpdateProgress updates the current item progress and active product name
func UpdateProgress(current int, name string) {
	statusMu.Lock()
	defer statusMu.Unlock()

	ActiveJobStatus.Current = current
	ActiveJobStatus.CurrentName = name
	ActiveJobStatus.UpdatedAt = time.Now()
}

// SetFailed marks the job as failed with an error message
func SetFailed(errStr string) {
	statusMu.Lock()
	defer statusMu.Unlock()

	ActiveJobStatus.Status = "failed"
	ActiveJobStatus.ErrorMessage = errStr
	ActiveJobStatus.UpdatedAt = time.Now()
}

// SetCompleted marks the job as completed successfully
func SetCompleted() {
	statusMu.Lock()
	defer statusMu.Unlock()

	ActiveJobStatus.Status = "completed"
	ActiveJobStatus.UpdatedAt = time.Now()
}

// AddLog pushes a new log line to the list (max 15 lines, FIFO)
func AddLog(line string) {
	statusMu.Lock()
	defer statusMu.Unlock()

	// Append log line
	ActiveJobStatus.Logs = append(ActiveJobStatus.Logs, line)
	
	// Keep last 15 logs
	if len(ActiveJobStatus.Logs) > 15 {
		ActiveJobStatus.Logs = ActiveJobStatus.Logs[len(ActiveJobStatus.Logs)-15:]
	}
	
	ActiveJobStatus.UpdatedAt = time.Now()
}

// GetStatus returns a thread-safe copy of the active job status
func GetStatus() ScraperJobStatus {
	statusMu.Lock()
	defer statusMu.Unlock()

	// Perform deep copy of slice to avoid concurrent map read/write slice headers
	logsCopy := make([]string, len(ActiveJobStatus.Logs))
	copy(logsCopy, ActiveJobStatus.Logs)

	return ScraperJobStatus{
		Status:       ActiveJobStatus.Status,
		Keyword:      ActiveJobStatus.Keyword,
		Total:        ActiveJobStatus.Total,
		Current:      ActiveJobStatus.Current,
		CurrentName:  ActiveJobStatus.CurrentName,
		Logs:         logsCopy,
		ErrorMessage: ActiveJobStatus.ErrorMessage,
		UpdatedAt:    ActiveJobStatus.UpdatedAt,
	}
}
