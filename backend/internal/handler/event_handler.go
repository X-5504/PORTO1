// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

type EventHandler struct {
	service *service.EventService
	log     *slog.Logger
}

type CreateEventRequest struct {
	EventType   model.EventType  `json:"event_type"`
	Title       string           `json:"title"`
	Description *string          `json:"description"`
	VenueLat    *decimal.Decimal `json:"venue_lat"`
	VenueLng    *decimal.Decimal `json:"venue_lng"`
	ScheduledAt time.Time        `json:"scheduled_at"`
}

func NewEventHandler(service *service.EventService, log *slog.Logger) *EventHandler {
	return &EventHandler{service: service, log: log}
}

func (h *EventHandler) RegisterRoutes(r chi.Router) {
	r.With(middleware.Validate[CreateEventRequest](h.log)).Post("/events", h.CreateEvent)
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	payload, ok := middleware.Validated[CreateEventRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}
	event := payload.ToEvent(authUser.UserID)
	inserted, err := h.service.CreateEvent(r.Context(), event)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"event": inserted})
}

func (p CreateEventRequest) Validate() error {
	if strings.TrimSpace(p.Title) == "" {
		return errors.New("title is required")
	}
	if p.VenueLat == nil {
		return errors.New("venue_lat is required")
	}
	if p.VenueLng == nil {
		return errors.New("venue_lng is required")
	}
	return p.ToEvent("request-user").Validate(time.Now().UTC())
}

func (p CreateEventRequest) ToEvent(userID string) model.Event {
	event := model.Event{
		CreatorID:   userID,
		EventType:   p.EventType,
		Title:       strings.TrimSpace(p.Title),
		Description: p.Description,
		ScheduledAt: p.ScheduledAt,
	}
	if p.VenueLat != nil {
		event.VenueLat = *p.VenueLat
	}
	if p.VenueLng != nil {
		event.VenueLng = *p.VenueLng
	}
	return event
}
