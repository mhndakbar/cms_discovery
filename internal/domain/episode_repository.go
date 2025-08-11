package domain

type EpisodeRepository interface {
	// Create a new episode and return its ID
	Create(episode *Episode) (int64, error)

	// Update an existing episode
	Update(episode *Episode) error

	// Get a single episode by ID
	GetByID(id int64) (*Episode, error)

	// List episodes for a specific show, with pagination
	ListByShow(showID int64, page Page) ([]Episode, error)

	// Delete an episode by ID
	Delete(id int64) error
}
