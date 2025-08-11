package domain

import "time"

type ShowType string

const (
	ShowTypePodcast     ShowType = "podcast"
	ShowTypeDocumentary ShowType = "documentary"
)

type Show struct {
	ID          int64
	Type        ShowType
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
