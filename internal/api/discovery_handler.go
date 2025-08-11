package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mhndakbar/cms-discovery/internal/app"
	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/mhndakbar/cms-discovery/internal/dto"
)

type DiscoveryHandler struct {
	shows *app.ShowService
}

func NewDiscoveryHandler(shows *app.ShowService) *DiscoveryHandler {
	return &DiscoveryHandler{shows: shows}
}

// GET /v1/discovery/shows?type=podcast&category=History&keyword=war&limit=10&offset=0
func (h *DiscoveryHandler) ListShows(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := parseIntDefault(q.Get("limit"), 20)
	offset := parseIntDefault(q.Get("offset"), 0)
	page := domain.Page{Limit: limit, Offset: offset}

	// optional filters
	var typePtr *domain.ShowType
	if t := strings.TrimSpace(q.Get("type")); t != "" {
		tmp := domain.ShowType(t)
		typePtr = &tmp
	}

	var catPtr *string
	if c := strings.TrimSpace(q.Get("category")); c != "" {
		clean := c
		catPtr = &clean
	}

	var kwPtr *string
	if k := strings.TrimSpace(q.Get("keyword")); k != "" {
		kw := k
		kwPtr = &kw
	}

	var langPtr *string
	if l := strings.TrimSpace(q.Get("language")); l != "" {
		lang := l
		langPtr = &lang
	}

	filter := domain.ShowFilter{
		Type:     typePtr,
		Category: catPtr,
		Keyword:  kwPtr,
		Language: langPtr,
	}

	var (
		items []domain.Show
		err   error
	)

	if hasFilters(filter) {
		items, err = h.shows.SearchShows(r.Context(), filter, page)
	} else {
		items, err = h.shows.ListShows(r.Context(), page)
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to list shows: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	out := make([]dto.ShowResponse, 0, len(items))
	for _, sh := range items {
		out = append(out, toShowResponse(sh))
	}
	writeJSON(w, http.StatusOK, out)
}

func hasFilters(f domain.ShowFilter) bool {
	return f.Type != nil || (f.Category != nil && strings.TrimSpace(*f.Category) != "") ||
		(f.Keyword != nil && strings.TrimSpace(*f.Keyword) != "") ||
		(f.Language != nil && strings.TrimSpace(*f.Language) != "")
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return def
	}
	return n
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func toShowResponse(sh domain.Show) dto.ShowResponse {
	return dto.ShowResponse{
		ID:          sh.ID,
		Title:       sh.Title,
		Description: sh.Description,
		Type:        string(sh.Type),
		Category:    sh.Category,
		Language:    sh.Language,
		DurationSec: int(sh.Duration / time.Second),
		PublishDate: derefTime(sh.PublishDate),
		MediaURL:    sh.MediaURL,
		Source:      string(sh.Source),
		CreatedAt:   sh.CreatedAt,
		UpdatedAt:   sh.UpdatedAt,
	}
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}
