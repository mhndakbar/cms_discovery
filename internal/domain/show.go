package domain

import "time"

type ShowType string

type Source string

const (
	ShowTypePodcast     ShowType = "podcast"
	ShowTypeDocumentary ShowType = "documentary"

	SourceYoutube Source = "youtube"
)

type Show struct {
	ID          int64
	Type        ShowType
	Title       string
	Description string
	Category    string
	Language    string
	Duration    time.Duration
	PublishDate *time.Time
	MediaURL    string
	Source      Source
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
