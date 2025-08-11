// api/cms_handler.go
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mhndakbar/cms-discovery/internal/app"
	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/mhndakbar/cms-discovery/internal/dto"
)

type CMSHandler struct {
	ShowService app.ShowService
}

func NewCMSHandler(showService app.ShowService) *CMSHandler {
	return &CMSHandler{ShowService: showService}
}

// POST /v1/cms/shows
// request body: {title: string, description: string, type: string, category: string, language: string, duration_sec: int, publish_date: string, media_url: string, source: string}
// response body: {id: int64}
func (h *CMSHandler) CreateShow(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateShowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Could not decode request body", http.StatusBadRequest)
		return
	}

	show := domain.Show{
		Type:        domain.ShowType(req.Type),
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Language:    req.Language,
		Duration:    time.Duration(req.DurationSec) * time.Second,
		MediaURL:    req.MediaURL,
		Source:      domain.Source(req.Source),
	}

	if req.PublishDate != "" {
		t, err := time.Parse(time.RFC3339, req.PublishDate)
		if err != nil {
			http.Error(w, "invalid publish_date", http.StatusBadRequest)
			return
		}
		show.PublishDate = &t
	}

	id, err := h.ShowService.CreateShow(r.Context(), &show)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create show: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"id": id})
}

// PATCH /v1/cms/shows/{id}
// request body: {title: string, description: string, category: string, language: string, duration_sec: int, publish_date: string, media_url: string, source: string}
func (h *CMSHandler) UpdateShow(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid show id", http.StatusBadRequest)
		return
	}

	var req dto.UpdateShowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	show, err := h.ShowService.UpdateShow(r.Context(), id, req)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to update show: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(toShowResponse(show))
}

// GET /v1/cms/shows/{id}
// response body: {id: int64, title: string, description: string, type: string, category: string, language: string, duration_sec: int, publish_date: string, media_url: string, source: string}
func (h *CMSHandler) GetShow(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid show id", http.StatusBadRequest)
		return
	}

	show, err := h.ShowService.GetShow(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get show: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(toShowResponse(*show))
}

// DELETE /v1/cms/shows/{id}
func (h *CMSHandler) DeleteShow(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid show id", http.StatusBadRequest)
		return
	}

	err = h.ShowService.DeleteShow(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to delete show: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"message": "show deleted successfully"})
}
