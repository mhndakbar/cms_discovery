package postgres

import (
	"context"

	"github.com/mhndakbar/cms-discovery/internal/db"
	"github.com/mhndakbar/cms-discovery/internal/domain"
)

type categoryRepository struct {
	q *db.Queries
}

func NewCategoryRepository(q *db.Queries) domain.CategoryRepository {
	return &categoryRepository{q: q}
}

func (r *categoryRepository) Create(ctx context.Context, cat *domain.Category) (int64, error) {
	res, err := r.q.CreateCategory(ctx, cat.Name)
	if err != nil {
		return 0, err
	}
	return res.ID, nil
}

func (r *categoryRepository) Update(ctx context.Context, cat *domain.Category) error {
	_, err := r.q.UpdateCategory(ctx, db.UpdateCategoryParams{
		ID:   cat.ID,
		Name: cat.Name,
	})
	return err
}

func (r *categoryRepository) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	row, err := r.q.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &domain.Category{
		ID:        row.ID,
		Name:      row.Name,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *categoryRepository) List(ctx context.Context, page domain.Page) ([]domain.Category, error) {
	rows, err := r.q.ListCategories(ctx, db.ListCategoriesParams{
		Limit:  int32(page.Limit),
		Offset: int32(page.Offset),
	})
	if err != nil {
		return nil, err
	}

	var categories []domain.Category
	for _, row := range rows {
		categories = append(categories, domain.Category{
			ID:        row.ID,
			Name:      row.Name,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return categories, nil
}

func (r *categoryRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteCategory(ctx, id)
}
