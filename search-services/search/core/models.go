package core

import "time"

const (
	SubjectUpdated = "xkcd.db.updated"
	SubjectReset   = "xkcd.db.reset"
)

type Comic struct {
	ID       int64
	ImageURL string
	URL      string
	Date     time.Time
}
