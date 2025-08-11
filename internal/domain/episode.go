package domain

import "time"

type Source string

const (
	SourceYoutube Source = "youtube"
	// Add more sources here
)

type Episode struct {
	ID          int64
	ShowID      int64
	CategoryID  int64
	Title       string
	Description string
	Language    string
	Duration    time.Duration
	PublishDate *time.Time
	MediaURL    string
	Source      Source
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
