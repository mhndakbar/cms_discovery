package domain

type CategoryRepository interface {
	// Create a new category and return its ID
	Create(category *Category) (int64, error)

	// Update an existing category
	Update(category *Category) error

	// Get a category by ID
	GetByID(id int64) (*Category, error)

	// List all categories (optional: with pagination if you expect many)
	List(page Page) ([]Category, error)

	// Delete a category by ID
	Delete(id int64) error
}
