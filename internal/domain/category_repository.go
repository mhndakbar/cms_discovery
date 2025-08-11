package domain

import "context"

type CategoryRepository interface {
	// Create a new category and return its ID
	Create(ctx context.Context, category *Category) (int64, error)

	// Update an existing category
	Update(ctx context.Context, category *Category) error

	// Get a category by ID
	GetByID(ctx context.Context, id int64) (*Category, error)

	// List all categories (optional: with pagination if you expect many)
	List(ctx context.Context, page Page) ([]Category, error)

	// Delete a category by ID
	Delete(ctx context.Context, id int64) error
}
