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

	searchReq := dto.SearchShowsRequest{}

	if t := strings.TrimSpace(q.Get("type")); t != "" {
		searchReq.Type = &t
	}
	if c := strings.TrimSpace(q.Get("category")); c != "" {
		searchReq.Category = &c
	}
	if k := strings.TrimSpace(q.Get("keyword")); k != "" {
		searchReq.Keyword = &k
	}
	if l := strings.TrimSpace(q.Get("language")); l != "" {
		searchReq.Language = &l
	}

	var (
		items []domain.Show
		err   error
	)

	items, err = h.shows.SearchShows(r.Context(), searchReq, page)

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
