package core

import "time"

type ServiceStatus string

const (
	StatusRunning ServiceStatus = "running"
	StatusIdle    ServiceStatus = "idle"

	SubjectUpdated = "xkcd.db.updated"
	SubjectReset   = "xkcd.db.reset"
)

type DBStats struct {
	WordsTotal    int
	WordsUnique   int
	ComicsFetched int
}

type ServiceStats struct {
	DBStats
	ComicsTotal int
}

type Comics struct {
	ID       int
	URL      *string
	Words    []string
	ImageURL *string
	Date     *time.Time
	StatusOK bool
}

type XKCDInfo struct {
	ID         int
	URL        string
	Title      string
	ImageURL   string
	Alt        string
	Transcript string
	SafeTitle  string
	Date       *time.Time
}
