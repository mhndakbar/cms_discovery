package dto

import "time"

type CreateShowRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	CategoryID  int64  `json:"category_id"`
	Language    string `json:"language"`
	DurationSec int    `json:"duration_sec"`
	PublishDate string `json:"publish_date"`
	MediaURL    string `json:"media_url"`
	Source      string `json:"source"`
}

type UpdateShowRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	CategoryID  *int64  `json:"category_id,omitempty"`
	Language    *string `json:"language,omitempty"`
	DurationSec *int    `json:"duration_sec,omitempty"`
	PublishDate *string `json:"publish_date,omitempty"`
	MediaURL    *string `json:"media_url,omitempty"`
	Source      *string `json:"source,omitempty"`
}

type ShowResponse struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	CategoryID  int64     `json:"category_id"`
	Language    string    `json:"language"`
	DurationSec int       `json:"duration_sec"`
	PublishDate time.Time `json:"publish_date"`
	MediaURL    string    `json:"media_url"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
