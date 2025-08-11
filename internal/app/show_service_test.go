package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/mhndakbar/cms-discovery/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockShowRepository struct {
	mock.Mock
}

func (m *MockShowRepository) Create(ctx context.Context, show *domain.Show) (int64, error) {
	args := m.Called(ctx, show)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockShowRepository) Update(ctx context.Context, show *domain.Show) error {
	args := m.Called(ctx, show)
	return args.Error(0)
}

func (m *MockShowRepository) GetByID(ctx context.Context, id int64) (*domain.Show, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Show), args.Error(1)
}

func (m *MockShowRepository) List(ctx context.Context, page domain.Page) ([]domain.Show, error) {
	args := m.Called(ctx, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Show), args.Error(1)
}

func (m *MockShowRepository) SearchWithFilters(ctx context.Context, filter domain.ShowFilter, page domain.Page) ([]domain.Show, error) {
	args := m.Called(ctx, filter, page)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Show), args.Error(1)
}

func (m *MockShowRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestShowService_CreateShow(t *testing.T) {
	tests := []struct {
		name          string
		show          *domain.Show
		setupMocks    func(*MockShowRepository)
		expectedID    int64
		expectedError string
	}{
		{
			name: "successful show creation",
			show: &domain.Show{
				Title:       "Test Podcast",
				Type:        domain.ShowTypePodcast,
				MediaURL:    "https://example.com/podcast.mp3",
				Duration:    30 * time.Minute,
				Category:    "category",
				Description: "A test podcast",
			},
			setupMocks: func(repo *MockShowRepository) {
				repo.On("Create", mock.Anything, mock.MatchedBy(func(s *domain.Show) bool {
					return s.Title == "Test Podcast" && s.Type == domain.ShowTypePodcast
				})).Return(int64(1), nil)
			},
			expectedID:    1,
			expectedError: "",
		},
		{
			name: "successful documentary creation",
			show: &domain.Show{
				Title:       "Test Documentary",
				Type:        domain.ShowTypeDocumentary,
				MediaURL:    "https://example.com/doc.mp4",
				Duration:    60 * time.Minute,
				Category:    "category",
				Description: "A test documentary",
			},
			setupMocks: func(repo *MockShowRepository) {
				repo.On("Create", mock.Anything, mock.MatchedBy(func(s *domain.Show) bool {
					return s.Title == "Test Documentary" && s.Type == domain.ShowTypeDocumentary
				})).Return(int64(2), nil)
			},
			expectedID:    2,
			expectedError: "",
		},
		{
			name:          "nil show",
			show:          nil,
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "validation error",
		},
		{
			name: "empty title",
			show: &domain.Show{
				Title:    "",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/podcast.mp3",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "title is required",
		},
		{
			name: "whitespace title",
			show: &domain.Show{
				Title:    "   ",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/podcast.mp3",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "title is required",
		},
		{
			name: "invalid show type",
			show: &domain.Show{
				Title:    "Test Show",
				Type:     "invalid_type",
				MediaURL: "https://example.com/show.mp3",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "invalid show type",
		},
		{
			name: "empty media URL",
			show: &domain.Show{
				Title:    "Test Show",
				Type:     domain.ShowTypePodcast,
				MediaURL: "",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "media url is required",
		},
		{
			name: "zero duration",
			show: &domain.Show{
				Title:    "Test Show",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/show.mp3",
				Duration: 0,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "validation error",
		},
		{
			name: "negative duration",
			show: &domain.Show{
				Title:    "Test Show",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/show.mp3",
				Duration: -5 * time.Minute,
				Category: "category",
			},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedID:    0,
			expectedError: "validation error",
		},
		{
			name: "repository create error",
			show: &domain.Show{
				Title:    "Test Show",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/show.mp3",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			setupMocks: func(repo *MockShowRepository) {
				repo.On("Create", mock.Anything, mock.Anything).Return(int64(0), errors.New("database error"))
			},
			expectedID:    0,
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			id, err := service.CreateShow(context.Background(), tt.show)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, int64(0), id)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, id)
				assert.NotZero(t, tt.show.CreatedAt)
				assert.NotZero(t, tt.show.UpdatedAt)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestShowService_UpdateShow(t *testing.T) {
	tests := []struct {
		name          string
		id            int64
		req           dto.UpdateShowRequest
		setupMocks    func(*MockShowRepository)
		expectedShow  domain.Show
		expectedError string
	}{
		{
			name: "successful show update",
			id:   1,
			req: dto.UpdateShowRequest{
				Title: stringPtr("Updated Title"),
			},
			setupMocks: func(repo *MockShowRepository) {
				existingShow := &domain.Show{
					ID:       1,
					Title:    "Original Title",
					Type:     domain.ShowTypePodcast,
					MediaURL: "https://example.com/original.mp3",
					Duration: 30 * time.Minute,
					Category: "original",
				}
				repo.On("GetByID", mock.Anything, int64(1)).Return(existingShow, nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(s *domain.Show) bool {
					return s.ID == 1 && s.Title == "Updated Title"
				})).Return(nil)
			},
			expectedShow: domain.Show{
				ID:       1,
				Title:    "Updated Title",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/original.mp3",
				Duration: 30 * time.Minute,
				Category: "original",
			},
			expectedError: "",
		},
		{
			name:          "zero show ID",
			id:            0,
			req:           dto.UpdateShowRequest{},
			setupMocks:    func(repo *MockShowRepository) {},
			expectedShow:  domain.Show{},
			expectedError: "show id is required",
		},
		{
			name: "repository update error",
			id:   1,
			req: dto.UpdateShowRequest{
				Title: stringPtr("Updated Title"),
			},
			setupMocks: func(repo *MockShowRepository) {
				existingShow := &domain.Show{
					ID:       1,
					Title:    "Original Title",
					Type:     domain.ShowTypePodcast,
					MediaURL: "https://example.com/original.mp3",
					Duration: 30 * time.Minute,
					Category: "original",
				}
				repo.On("GetByID", mock.Anything, int64(1)).Return(existingShow, nil)
				repo.On("Update", mock.Anything, mock.Anything).Return(errors.New("update failed"))
			},
			expectedShow:  domain.Show{},
			expectedError: "update failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			show, err := service.UpdateShow(context.Background(), tt.id, tt.req)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Equal(t, tt.expectedShow, show)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedShow.Title, show.Title)
				assert.Equal(t, tt.expectedShow.ID, show.ID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestShowService_GetShow(t *testing.T) {
	tests := []struct {
		name          string
		showID        int64
		setupMocks    func(*MockShowRepository)
		expectedShow  *domain.Show
		expectedError string
	}{
		{
			name:   "successful get show",
			showID: 1,
			setupMocks: func(repo *MockShowRepository) {
				show := &domain.Show{
					ID:       1,
					Title:    "Test Podcast",
					Type:     domain.ShowTypePodcast,
					MediaURL: "https://example.com/podcast.mp3",
					Duration: 30 * time.Minute,
					Category: "category",
				}
				repo.On("GetByID", mock.Anything, int64(1)).Return(show, nil)
			},
			expectedShow: &domain.Show{
				ID:       1,
				Title:    "Test Podcast",
				Type:     domain.ShowTypePodcast,
				MediaURL: "https://example.com/podcast.mp3",
				Duration: 30 * time.Minute,
				Category: "category",
			},
			expectedError: "",
		},
		{
			name:   "zero show ID",
			showID: 0,
			setupMocks: func(repo *MockShowRepository) {
			},
			expectedShow:  nil,
			expectedError: "show id is required",
		},
		{
			name:   "negative show ID",
			showID: -1,
			setupMocks: func(repo *MockShowRepository) {
			},
			expectedShow:  nil,
			expectedError: "show id is required",
		},
		{
			name:   "show not found",
			showID: 999,
			setupMocks: func(repo *MockShowRepository) {
				repo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("show not found"))
			},
			expectedShow:  nil,
			expectedError: "show not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			show, err := service.GetShow(context.Background(), tt.showID)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, show)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedShow, show)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestShowService_ListShows(t *testing.T) {
	tests := []struct {
		name          string
		page          domain.Page
		setupMocks    func(*MockShowRepository)
		expectedShows []domain.Show
		expectedError string
	}{
		{
			name: "successful list shows",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{
					{
						ID:       1,
						Title:    "Test Podcast",
						Type:     domain.ShowTypePodcast,
						MediaURL: "https://example.com/podcast.mp3",
						Duration: 30 * time.Minute,
						Category: "Technology",
					},
				}
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{
				{
					ID:       1,
					Title:    "Test Podcast",
					Type:     domain.ShowTypePodcast,
					MediaURL: "https://example.com/podcast.mp3",
					Duration: 30 * time.Minute,
					Category: "Technology",
				},
			},
			expectedError: "",
		},
		{
			name: "normalize page limits",
			page: domain.Page{
				Limit:  150,
				Offset: -5,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("List", mock.Anything, domain.Page{Limit: 20, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "empty shows list",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "repository list error",
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				repo.On("List", mock.Anything, domain.Page{Limit: 10, Offset: 0}).Return(nil, errors.New("list failed"))
			},
			expectedShows: nil,
			expectedError: "list failed",
		},
		{
			name: "zero limit normalization",
			page: domain.Page{
				Limit:  0,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("List", mock.Anything, domain.Page{Limit: 20, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			shows, err := service.ListShows(context.Background(), tt.page)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, shows)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedShows, shows)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestShowService_DeleteShow(t *testing.T) {
	tests := []struct {
		name          string
		showID        int64
		setupMocks    func(*MockShowRepository)
		expectedError string
	}{
		{
			name:   "successful delete show",
			showID: 1,
			setupMocks: func(repo *MockShowRepository) {
				repo.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			expectedError: "",
		},
		{
			name:   "zero show ID",
			showID: 0,
			setupMocks: func(repo *MockShowRepository) {
			},
			expectedError: "show id is required",
		},
		{
			name:   "negative show ID",
			showID: -1,
			setupMocks: func(repo *MockShowRepository) {
			},
			expectedError: "show id is required",
		},
		{
			name:   "repository delete error",
			showID: 1,
			setupMocks: func(repo *MockShowRepository) {
				repo.On("Delete", mock.Anything, int64(1)).Return(errors.New("delete failed"))
			},
			expectedError: "delete failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			err := service.DeleteShow(context.Background(), tt.showID)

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

func TestNormalizePage(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.Page
		expected domain.Page
	}{
		{"valid page", domain.Page{Limit: 10, Offset: 5}, domain.Page{Limit: 10, Offset: 5}},
		{"zero limit", domain.Page{Limit: 0, Offset: 0}, domain.Page{Limit: 20, Offset: 0}},
		{"negative limit", domain.Page{Limit: -5, Offset: 0}, domain.Page{Limit: 20, Offset: 0}},
		{"limit too high", domain.Page{Limit: 150, Offset: 0}, domain.Page{Limit: 20, Offset: 0}},
		{"negative offset", domain.Page{Limit: 10, Offset: -5}, domain.Page{Limit: 10, Offset: 0}},
		{"both invalid", domain.Page{Limit: 0, Offset: -10}, domain.Page{Limit: 20, Offset: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			normalizePage(&tt.input)
			assert.Equal(t, tt.expected, tt.input)
		})
	}
}

func TestTrimKeyword(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected *string
	}{
		{"nil keyword", nil, nil},
		{"empty string", stringPtr(""), nil},
		{"whitespace only", stringPtr("   "), nil},
		{"normal keyword", stringPtr("podcast"), stringPtr("podcast")},
		{"keyword with spaces", stringPtr("  podcast  "), stringPtr("podcast")},
		{"keyword with tabs", stringPtr("\tpodcast\t"), stringPtr("podcast")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trimKeyword(&tt.input)
			assert.Equal(t, tt.expected, tt.input)
		})
	}
}

func TestShowService_SearchShows(t *testing.T) {
	tests := []struct {
		name          string
		req           dto.SearchShowsRequest
		page          domain.Page
		setupMocks    func(*MockShowRepository)
		expectedShows []domain.Show
		expectedError string
	}{
		{
			name: "successful search with keyword",
			req: dto.SearchShowsRequest{
				Keyword: stringPtr("podcast"),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{
					{
						ID:       1,
						Title:    "Test Podcast",
						Type:     domain.ShowTypePodcast,
						MediaURL: "https://example.com/podcast.mp3",
						Duration: 30 * time.Minute,
						Category: "Technology",
					},
				}
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{Keyword: stringPtr("podcast")}, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{
				{
					ID:       1,
					Title:    "Test Podcast",
					Type:     domain.ShowTypePodcast,
					MediaURL: "https://example.com/podcast.mp3",
					Duration: 30 * time.Minute,
					Category: "Technology",
				},
			},
			expectedError: "",
		},
		{
			name: "search with type filter",
			req: dto.SearchShowsRequest{
				Type: stringPtr("podcast"),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{Type: showTypePtr(domain.ShowTypePodcast)}, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "search with category filter",
			req: dto.SearchShowsRequest{
				Category: stringPtr("Technology"),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{Category: stringPtr("Technology")}, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "trim keyword whitespace",
			req: dto.SearchShowsRequest{
				Keyword: stringPtr("  podcast  "),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{Keyword: stringPtr("podcast")}, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "empty keyword becomes nil",
			req: dto.SearchShowsRequest{
				Keyword: stringPtr("   "),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				shows := []domain.Show{}
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{}, domain.Page{Limit: 10, Offset: 0}).Return(shows, nil)
			},
			expectedShows: []domain.Show{},
			expectedError: "",
		},
		{
			name: "repository search error",
			req: dto.SearchShowsRequest{
				Keyword: stringPtr("test"),
			},
			page: domain.Page{
				Limit:  10,
				Offset: 0,
			},
			setupMocks: func(repo *MockShowRepository) {
				repo.On("SearchWithFilters", mock.Anything, domain.ShowFilter{Keyword: stringPtr("test")}, domain.Page{Limit: 10, Offset: 0}).Return(nil, errors.New("search failed"))
			},
			expectedShows: nil,
			expectedError: "search failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockShowRepository)
			tt.setupMocks(mockRepo)

			service := NewShowService(mockRepo)

			shows, err := service.SearchShows(context.Background(), tt.req, tt.page)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, shows)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedShows, shows)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func stringPtr(s string) *string {
	return &s
}

func showTypePtr(t domain.ShowType) *domain.ShowType {
	return &t
}
