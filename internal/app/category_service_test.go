package app

import (
	"context"
	"errors"
	"testing"

	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) Create(ctx context.Context, category *domain.Category) (int64, error) {
	args := m.Called(ctx, category)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockCategoryRepository) Update(ctx context.Context, category *domain.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockCategoryRepository) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

func (m *MockCategoryRepository) List(ctx context.Context, page domain.Page) ([]domain.Category, error) {
	args := m.Called(ctx, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Category), args.Error(1)
}

func (m *MockCategoryRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCategoryService_Create(t *testing.T) {
	tests := []struct {
		name          string
		categoryName  string
		setupMocks    func(*MockCategoryRepository)
		expectedID    int64
		expectedError string
	}{
		{
			name:         "successful category creation",
			categoryName: "Technology",
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Create", mock.Anything, &domain.Category{Name: "Technology"}).Return(int64(1), nil)
			},
			expectedID:    1,
			expectedError: "",
		},
		{
			name:         "successful category with trimmed spaces",
			categoryName: "  Science Fiction  ",
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Create", mock.Anything, &domain.Category{Name: "Science Fiction"}).Return(int64(2), nil)
			},
			expectedID:    2,
			expectedError: "",
		},
		{
			name:         "empty name",
			categoryName: "",
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedID:    0,
			expectedError: "name is required",
		},
		{
			name:         "whitespace only name",
			categoryName: "   ",
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedID:    0,
			expectedError: "name is required",
		},
		{
			name:         "repository create error",
			categoryName: "Technology",
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Create", mock.Anything, &domain.Category{Name: "Technology"}).Return(int64(0), errors.New("database error"))
			},
			expectedID:    0,
			expectedError: "database error",
		},
		{
			name:         "category with special characters",
			categoryName: "Tech & Gadgets",
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Create", mock.Anything, &domain.Category{Name: "Tech & Gadgets"}).Return(int64(3), nil)
			},
			expectedID:    3,
			expectedError: "",
		},
		{
			name:         "long category name",
			categoryName: "Very Long Category Name That Should Still Work",
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Create", mock.Anything, &domain.Category{Name: "Very Long Category Name That Should Still Work"}).Return(int64(4), nil)
			},
			expectedID:    4,
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCategoryRepository)
			tt.setupMocks(mockRepo)

			service := NewCategoryService(mockRepo)

			id, err := service.Create(context.Background(), tt.categoryName)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, int64(0), id)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, id)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestCategoryService_List(t *testing.T) {
	tests := []struct {
		name               string
		page               domain.Page
		setupMocks         func(*MockCategoryRepository)
		expectedCategories []domain.Category
		expectedError      string
	}{
		{
			name: "successful list categories",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockCategoryRepository) {
				categories := []domain.Category{
					{ID: 1, Name: "Technology"},
					{ID: 2, Name: "Science Fiction"},
					{ID: 3, Name: "Comedy"},
				}
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(categories, nil)
			},
			expectedCategories: []domain.Category{
				{ID: 1, Name: "Technology"},
				{ID: 2, Name: "Science Fiction"},
				{ID: 3, Name: "Comedy"},
			},
			expectedError: "",
		},
		{
			name: "normalize page limits",
			page: domain.Page{
				Limit:  150,
				Offset: -5,
			},
			setupMocks: func(repo *MockCategoryRepository) {
				categories := []domain.Category{}
				repo.On("List", mock.Anything, domain.Page{Limit: 20, Offset: 0}).Return(categories, nil)
			},
			expectedCategories: []domain.Category{},
			expectedError:      "",
		},
		{
			name: "empty categories list",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockCategoryRepository) {
				categories := []domain.Category{}
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(categories, nil)
			},
			expectedCategories: []domain.Category{},
			expectedError:      "",
		},
		{
			name: "repository list error",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(nil, errors.New("list failed"))
			},
			expectedCategories: nil,
			expectedError:      "list failed",
		},
		{
			name: "zero limit normalization",
			page: domain.Page{
				Limit:  0,
				Offset: 0,
			},
			setupMocks: func(repo *MockCategoryRepository) {
				categories := []domain.Category{}
				repo.On("List", mock.Anything, domain.Page{Limit: 20, Offset: 0}).Return(categories, nil)
			},
			expectedCategories: []domain.Category{},
			expectedError:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCategoryRepository)
			tt.setupMocks(mockRepo)

			service := NewCategoryService(mockRepo)

			categories, err := service.List(context.Background(), tt.page)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, categories)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCategories, categories)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestCategoryService_GetByID(t *testing.T) {
	tests := []struct {
		name             string
		categoryID       int64
		setupMocks       func(*MockCategoryRepository)
		expectedCategory *domain.Category
		expectedError    string
	}{
		{
			name:       "successful get category",
			categoryID: 1,
			setupMocks: func(repo *MockCategoryRepository) {
				category := &domain.Category{
					ID:   1,
					Name: "Technology",
				}
				repo.On("GetByID", mock.Anything, int64(1)).Return(category, nil)
			},
			expectedCategory: &domain.Category{
				ID:   1,
				Name: "Technology",
			},
			expectedError: "",
		},
		{
			name:       "zero category ID",
			categoryID: 0,
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedCategory: nil,
			expectedError:    "category id is required",
		},
		{
			name:       "negative category ID",
			categoryID: -1,
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedCategory: nil,
			expectedError:    "category id is required",
		},
		{
			name:       "category not found",
			categoryID: 999,
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("category not found"))
			},
			expectedCategory: nil,
			expectedError:    "category not found",
		},
		{
			name:       "large category ID",
			categoryID: 12345,
			setupMocks: func(repo *MockCategoryRepository) {
				category := &domain.Category{
					ID:   12345,
					Name: "Large ID Category",
				}
				repo.On("GetByID", mock.Anything, int64(12345)).Return(category, nil)
			},
			expectedCategory: &domain.Category{
				ID:   12345,
				Name: "Large ID Category",
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCategoryRepository)
			tt.setupMocks(mockRepo)

			service := NewCategoryService(mockRepo)

			category, err := service.GetByID(context.Background(), tt.categoryID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, category)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedCategory, category)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestCategoryService_Delete(t *testing.T) {
	tests := []struct {
		name          string
		categoryID    int64
		setupMocks    func(*MockCategoryRepository)
		expectedError string
	}{
		{
			name:       "successful delete category",
			categoryID: 1,
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			expectedError: "",
		},
		{
			name:       "zero category ID",
			categoryID: 0,
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedError: "category id is required",
		},
		{
			name:       "negative category ID",
			categoryID: -1,
			setupMocks: func(repo *MockCategoryRepository) {
			},
			expectedError: "category id is required",
		},
		{
			name:       "repository delete error",
			categoryID: 1,
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Delete", mock.Anything, int64(1)).Return(errors.New("delete failed"))
			},
			expectedError: "delete failed",
		},
		{
			name:       "large category ID",
			categoryID: 12345,
			setupMocks: func(repo *MockCategoryRepository) {
				repo.On("Delete", mock.Anything, int64(12345)).Return(nil)
			},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockCategoryRepository)
			tt.setupMocks(mockRepo)

			service := NewCategoryService(mockRepo)

			err := service.Delete(context.Background(), tt.categoryID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
