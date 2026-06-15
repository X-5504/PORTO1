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
)

type GarageHandler struct {
	service *service.GarageService
	log     *slog.Logger
}

type AddVehicleRequest struct {
	Make      string  `json:"make"`
	Model     string  `json:"model"`
	Year      int     `json:"year"`
	Nickname  *string `json:"nickname"`
	IsPrimary bool    `json:"is_primary"`
}

func NewGarageHandler(service *service.GarageService, log *slog.Logger) *GarageHandler {
	return &GarageHandler{service: service, log: log}
}

func (h *GarageHandler) RegisterRoutes(r chi.Router) {
	r.Get("/garage", h.ListGarage)
	r.With(middleware.Validate[AddVehicleRequest](h.log)).Post("/garage/vehicles", h.AddVehicle)
	r.Put("/garage/vehicles/{vehicle_id}/primary", h.SetPrimary)
}

func (h *GarageHandler) ListGarage(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	vehicles, err := h.service.ListGarage(r.Context(), authUser.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"vehicles": vehicles})
}

func (h *GarageHandler) AddVehicle(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	payload, ok := middleware.Validated[AddVehicleRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}
	vehicle := payload.ToVehicle(authUser.UserID)
	inserted, err := h.service.AddVehicle(r.Context(), vehicle)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"vehicle": inserted})
}

func (h *GarageHandler) SetPrimary(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	vehicleID := chi.URLParam(r, "vehicle_id")
	if err := h.service.SetPrimary(r.Context(), authUser.UserID, vehicleID); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (p AddVehicleRequest) Validate() error {
	if strings.TrimSpace(p.Make) == "" {
		return errors.New("make is required")
	}
	if strings.TrimSpace(p.Model) == "" {
		return errors.New("model is required")
	}
	vehicle := p.ToVehicle("request-user")
	return vehicle.Validate(time.Now().UTC())
}

func (p AddVehicleRequest) ToVehicle(userID string) model.Vehicle {
	return model.Vehicle{
		UserID:    userID,
		Make:      strings.TrimSpace(p.Make),
		Model:     strings.TrimSpace(p.Model),
		Year:      p.Year,
		Nickname:  p.Nickname,
		IsPrimary: p.IsPrimary,
	}
}
