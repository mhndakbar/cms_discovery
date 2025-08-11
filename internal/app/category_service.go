package app

import (
	"context"
	"errors"
	"strings"

	"github.com/mhndakbar/cms-discovery/internal/domain"
)

type CategoryService struct {
	CategoryRepo domain.CategoryRepository
}

func NewCategoryService(repo domain.CategoryRepository) *CategoryService {
	return &CategoryService{CategoryRepo: repo}
}

func (c *CategoryService) Create(ctx context.Context, name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("name is required")
	}

	return c.CategoryRepo.Create(ctx, &domain.Category{Name: name})
}

func (c *CategoryService) List(ctx context.Context, p domain.Page) ([]domain.Category, error) {
	normalizePage(&p)
	return c.CategoryRepo.List(ctx, p)
}

func (c *CategoryService) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	if id <= 0 {
		return nil, errors.New("category id is required")
	}
	return c.CategoryRepo.GetByID(ctx, id)
}

func (c *CategoryService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("category id is required")
	}
	return c.CategoryRepo.Delete(ctx, id)
}
