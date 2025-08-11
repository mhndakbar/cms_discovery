package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/domain"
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

func (s *ShowService) UpdateShow(ctx context.Context, show *domain.Show) error {
	if show.ID == 0 {
		return errors.New("show id is required")
	}

	show.UpdatedAt = time.Now()
	return s.ShowRepo.Update(ctx, show)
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

func (s *ShowService) SearchShows(ctx context.Context, f domain.ShowFilter, p domain.Page) ([]domain.Show, error) {
	normalizePage(&p)
	trimKeyword(&f.Keyword)

	shows, err := s.ShowRepo.SearchWithFilters(ctx, f, p)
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
