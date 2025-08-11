package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/db"
	"github.com/mhndakbar/cms-discovery/internal/domain"
)

type showRepository struct {
	q *db.Queries
}

func NewShowRepository(q *db.Queries) domain.ShowRepository {
	return &showRepository{q: q}
}

func (r *showRepository) Create(ctx context.Context, show *domain.Show) (int64, error) {
	res, err := r.q.CreateShow(ctx, db.CreateShowParams{
		Type:        db.ShowType(show.Type),
		Title:       show.Title,
		Description: show.Description,
		Category:    sql.NullString{String: show.Category, Valid: show.Category != ""},
		Language:    show.Language,
		Duration:    int32(show.Duration.Seconds()),
		PublishDate: sql.NullTime{Time: func() time.Time {
			if show.PublishDate != nil {
				return *show.PublishDate
			}
			return time.Time{}
		}(), Valid: show.PublishDate != nil},
		MediaUrl: show.MediaURL,
		Source:   string(show.Source),
	})
	if err != nil {
		return 0, err
	}
	return res.ID, nil
}

func (r *showRepository) Update(ctx context.Context, show *domain.Show) error {
	_, err := r.q.UpdateShow(ctx, db.UpdateShowParams{
		ID:          show.ID,
		Type:        db.ShowType(show.Type),
		Title:       show.Title,
		Description: show.Description,
		Category:    sql.NullString{String: show.Category, Valid: show.Category != ""},
		Language:    show.Language,
		Duration:    int32(show.Duration.Seconds()),
		PublishDate: nullTime(show.PublishDate),
		MediaUrl:    show.MediaURL,
		Source:      string(show.Source),
	})
	return err
}

func (r *showRepository) GetByID(ctx context.Context, id int64) (*domain.Show, error) {
	row, err := r.q.GetShowByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &domain.Show{
		ID:          row.ID,
		Type:        domain.ShowType(row.Type),
		Title:       row.Title,
		Description: row.Description,
		Category:    row.Category.String,
		Language:    row.Language,
		Duration:    time.Duration(row.Duration) * time.Second,
		PublishDate: &row.PublishDate.Time,
		MediaURL:    row.MediaUrl,
		Source:      domain.Source(row.Source),
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func (r *showRepository) List(ctx context.Context, page domain.Page) ([]domain.Show, error) {
	rows, err := r.q.ListShows(ctx, db.ListShowsParams{
		Limit:  int32(page.Limit),
		Offset: int32(page.Offset),
	})
	if err != nil {
		return nil, err
	}

	var shows []domain.Show
	for _, row := range rows {
		shows = append(shows, domain.Show{
			ID:          row.ID,
			Type:        domain.ShowType(row.Type),
			Title:       row.Title,
			Description: row.Description,
			Category:    row.Category.String,
			Language:    row.Language,
			Duration:    time.Duration(row.Duration) * time.Second,
			PublishDate: &row.PublishDate.Time,
			MediaURL:    row.MediaUrl,
			Source:      domain.Source(row.Source),
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return shows, nil
}

func (r *showRepository) SearchWithFilters(ctx context.Context, filter domain.ShowFilter, page domain.Page) ([]domain.Show, error) {
	var rows []db.Show
	var err error

	params := db.SearchWithFiltersParams{
		Lim: int32(page.Limit),
		Off: int32(page.Offset),
	}

	if filter.Type != nil {
		params.Type = sql.NullString{String: string(*filter.Type), Valid: true}
	}
	if filter.Category != nil {
		params.Category = sql.NullString{String: *filter.Category, Valid: true}
	}
	if filter.Keyword != nil {
		params.Keyword = sql.NullString{String: *filter.Keyword, Valid: true}
	}
	if filter.Language != nil {
		params.Language = sql.NullString{String: *filter.Language, Valid: true}
	}

	rows, err = r.q.SearchWithFilters(ctx, params)

	if err != nil {
		return nil, err
	}

	var shows []domain.Show
	for _, row := range rows {
		shows = append(shows, domain.Show{
			ID:          row.ID,
			Type:        domain.ShowType(row.Type),
			Title:       row.Title,
			Description: row.Description,
			Category:    row.Category.String,
			Language:    row.Language,
			Duration:    time.Duration(row.Duration) * time.Second,
			PublishDate: &row.PublishDate.Time,
			MediaURL:    row.MediaUrl,
			Source:      domain.Source(row.Source),
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return shows, nil
}

func (r *showRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteShow(ctx, id)
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}
