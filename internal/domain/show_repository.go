package domain

type ShowRepository interface {
	// Create a new show and return its ID
	Create(show *Show) (int64, error)

	// Update an existing show
	Update(show *Show) error

	// Get a single show by ID
	GetByID(id int64) (*Show, error)

	// List shows with optional filters + pagination
	List(filter ShowFilter, page Page) ([]Show, error)

	// Delete a show by ID
	Delete(id int64) error
}
