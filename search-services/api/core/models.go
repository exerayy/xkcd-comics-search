package core

import "time"

type contextKey string

type UpdateStatus string
type Role string

const (
	StatusUpdateUnknown UpdateStatus = "unknown"
	StatusUpdateIdle    UpdateStatus = "idle"
	StatusUpdateRunning UpdateStatus = "running"

	RoleAdmin Role = "superuser"
	RoleUser  Role = "user"

	NameKey contextKey = "name"
	RoleKey contextKey = "role"
)

type UpdateStats struct {
	WordsTotal    int64
	WordsUnique   int64
	ComicsFetched int64
	ComicsTotal   int64
}

type Comics struct {
	ID       int64
	ImageURL string
	PageURL  string
	Date     time.Time
	Score    int
}

type Claims struct {
	Name string
	Role string
}
