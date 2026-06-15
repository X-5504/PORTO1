// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

type TripHandler struct {
	service *service.TripService
	log     *slog.Logger
}

type LogTripRequest struct {
	VehicleID        *string                 `json:"vehicle_id"`
	StartedAt        time.Time               `json:"started_at"`
	EndedAt          time.Time               `json:"ended_at"`
	DistanceKm       *decimal.Decimal        `json:"distance_km"`
	AvgSpeedKmh      *decimal.Decimal        `json:"avg_speed_kmh"`
	TopSpeedKmh      *decimal.Decimal        `json:"top_speed_kmh"`
	FuelEconomyKmpl  *decimal.Decimal        `json:"fuel_economy_kmpl"`
	StartLat         *decimal.Decimal        `json:"start_lat"`
	StartLng         *decimal.Decimal        `json:"start_lng"`
	EndLat           *decimal.Decimal        `json:"end_lat"`
	EndLng           *decimal.Decimal        `json:"end_lng"`
	TelemetrySamples []model.TelemetrySample `json:"telemetry_samples"`
}

func NewTripHandler(service *service.TripService, log *slog.Logger) *TripHandler {
	return &TripHandler{service: service, log: log}
}

func (h *TripHandler) RegisterRoutes(r chi.Router) {
	r.With(middleware.Validate[LogTripRequest](h.log)).Post("/trips", h.LogTrip)
}

func (h *TripHandler) LogTrip(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	payload, ok := middleware.Validated[LogTripRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}

	trip := payload.ToTrip(authUser.UserID)
	inserted, err := h.service.LogTrip(r.Context(), trip)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trip":    inserted,
		"flagged": inserted.IsFlagged,
	})
}

func (p LogTripRequest) Validate() error {
	if p.DistanceKm == nil {
		return errors.New("distance_km is required")
	}
	if p.AvgSpeedKmh == nil {
		return errors.New("avg_speed_kmh is required")
	}
	if p.TopSpeedKmh == nil {
		return errors.New("top_speed_kmh is required")
	}
	if p.FuelEconomyKmpl == nil {
		return errors.New("fuel_economy_kmpl is required")
	}
	trip := p.ToTrip("request-user")
	return trip.Validate()
}

func (p LogTripRequest) ToTrip(userID string) *model.Trip {
	trip := &model.Trip{
		UserID:           userID,
		VehicleID:        p.VehicleID,
		StartedAt:        p.StartedAt,
		EndedAt:          p.EndedAt,
		StartLat:         p.StartLat,
		StartLng:         p.StartLng,
		EndLat:           p.EndLat,
		EndLng:           p.EndLng,
		TelemetrySamples: p.TelemetrySamples,
	}
	if p.DistanceKm != nil {
		trip.DistanceKm = *p.DistanceKm
	}
	if p.AvgSpeedKmh != nil {
		trip.AvgSpeedKmh = *p.AvgSpeedKmh
	}
	if p.TopSpeedKmh != nil {
		trip.TopSpeedKmh = *p.TopSpeedKmh
	}
	if p.FuelEconomyKmpl != nil {
		trip.FuelEconomyKmpl = *p.FuelEconomyKmpl
	}
	trip.TripDate = model.DeriveTripDate(trip.StartedAt)
	return trip
}
