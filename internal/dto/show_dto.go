package dto

import (
	"time"
)

type CreateShowRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Category    string `json:"category"`
	Language    string `json:"language"`
	DurationSec int    `json:"duration_sec"`
	PublishDate string `json:"publish_date"`
	MediaURL    string `json:"media_url"`
	Source      string `json:"source"`
}

type UpdateShowRequest struct {
	Title       *string `json:"title,omitempty"`
	Type        *string `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
	Category    *string `json:"category,omitempty"`
	Language    *string `json:"language,omitempty"`
	DurationSec *int    `json:"duration_sec,omitempty"`
	PublishDate *string `json:"publish_date,omitempty"`
	MediaURL    *string `json:"media_url,omitempty"`
	Source      *string `json:"source,omitempty"`
}

type SearchShowsRequest struct {
	Type     *string `json:"type,omitempty"`
	Category *string `json:"category,omitempty"`
	Keyword  *string `json:"keyword,omitempty"`
	Language *string `json:"language,omitempty"`
}

type ShowResponse struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Category    string    `json:"category"`
	Language    string    `json:"language"`
	DurationSec int       `json:"duration_sec"`
	PublishDate time.Time `json:"publish_date"`
	MediaURL    string    `json:"media_url"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
