package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/mhndakbar/cms-discovery/internal/dto"
)

var (
	ErrValidation = errors.New("validation error")
)

type ShowService struct {
	ShowRepo domain.ShowRepository
}

func NewShowService(repo domain.ShowRepository) *ShowService { return &ShowService{ShowRepo: repo} }

func (s *ShowService) CreateShow(ctx context.Context, show *domain.Show) (int64, error) {
	if err := validateShow(show); err != nil {
		return 0, err
	}

	show.CreatedAt = time.Now()
	show.UpdatedAt = time.Now()
	return s.ShowRepo.Create(ctx, show)
}

func (s *ShowService) UpdateShow(ctx context.Context, id int64, req dto.UpdateShowRequest) (domain.Show, error) {
	if id == 0 {
		return domain.Show{}, errors.New("show id is required")
	}

	existing, err := s.ShowRepo.GetByID(ctx, id)
	if err != nil {
		return domain.Show{}, err
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Type != nil {
		existing.Type = domain.ShowType(*req.Type)
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Category != nil {
		existing.Category = *req.Category
	}
	if req.Language != nil {
		existing.Language = *req.Language
	}
	if req.DurationSec != nil {
		existing.Duration = time.Duration(*req.DurationSec) * time.Second
	}
	if req.PublishDate != nil {
		t, err := time.Parse(time.RFC3339, *req.PublishDate)
		if err != nil {
			return domain.Show{}, fmt.Errorf("invalid publish_date: %w", err)
		}
		existing.PublishDate = &t
	}
	if req.MediaURL != nil {
		existing.MediaURL = *req.MediaURL
	}
	if req.Source != nil {
		existing.Source = domain.Source(*req.Source)
	}

	err = s.ShowRepo.Update(ctx, existing)
	if err != nil {
		return domain.Show{}, err
	}

	return *existing, nil
}

func (s *ShowService) GetShow(ctx context.Context, id int64) (*domain.Show, error) {
	if id <= 0 {
		return nil, errors.New("show id is required")
	}

	show, err := s.ShowRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return show, nil
}

func (s *ShowService) ListShows(ctx context.Context, p domain.Page) ([]domain.Show, error) {
	normalizePage(&p)

	shows, err := s.ShowRepo.List(ctx, p)
	if err != nil {
		return nil, err
	}

	return shows, nil
}

func (s *ShowService) SearchShows(ctx context.Context, req dto.SearchShowsRequest, p domain.Page) ([]domain.Show, error) {
	normalizePage(&p)

	hasFilters := req.Type != nil || req.Category != nil || req.Keyword != nil || req.Language != nil

	if !hasFilters {
		shows, err := s.ShowRepo.List(ctx, p)
		if err != nil {
			return nil, err
		}
		return shows, nil
	}

	filter := domain.ShowFilter{}

	if req.Type != nil {
		showType := domain.ShowType(*req.Type)
		filter.Type = &showType
	}
	if req.Category != nil {
		filter.Category = req.Category
	}
	if req.Keyword != nil {
		trimKeyword(&req.Keyword)
		filter.Keyword = req.Keyword
	}
	if req.Language != nil {
		filter.Language = req.Language
	}

	shows, err := s.ShowRepo.SearchWithFilters(ctx, filter, p)
	if err != nil {
		return nil, err
	}

	return shows, nil
}

func (s *ShowService) DeleteShow(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("show id is required")
	}

	err := s.ShowRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func validateShow(show *domain.Show) error {
	if show == nil {
		return ErrValidation
	}
	if show.Title == "" || len(strings.TrimSpace(show.Title)) == 0 {
		return errors.New("title is required")
	}
	if show.Type != domain.ShowTypePodcast && show.Type != domain.ShowTypeDocumentary {
		return errors.New("invalid show type")
	}
	if show.MediaURL == "" {
		return errors.New("media url is required")
	}
	if show.Duration <= 0 {
		return ErrValidation
	}
	return nil
}

func normalizePage(p *domain.Page) {
	if p.Limit <= 0 || p.Limit > 100 {
		p.Limit = 20
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
}

func trimKeyword(k **string) {
	if k == nil || *k == nil {
		return
	}
	kk := strings.TrimSpace(**k)
	if kk == "" {
		*k = nil
	} else {
		*k = &kk
	}
}
