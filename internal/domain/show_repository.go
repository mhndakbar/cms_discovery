package domain

import "context"

type ShowRepository interface {
	// Create a new show and return its ID
	Create(ctx context.Context, show *Show) (int64, error)

	// Update an existing show
	Update(ctx context.Context, show *Show) error

	// Get a single show by ID
	GetByID(ctx context.Context, id int64) (*Show, error)

	// List shows with optional filters + pagination
	List(ctx context.Context, page Page) ([]Show, error)

	// Search shows with optional filters + pagination
	SearchWithFilters(ctx context.Context, filter ShowFilter, page Page) ([]Show, error)

	// Delete a show by ID
	Delete(ctx context.Context, id int64) error
}
