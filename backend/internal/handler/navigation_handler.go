// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"overtake/backend/internal/model"
	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

type NavigationHandler struct {
	service *service.NavigationService
	log     *slog.Logger
}

type RouteRequest struct {
	From GeoPointRequest `json:"from"`
	To   GeoPointRequest `json:"to"`
}

type PlaceRequest struct {
	Query string `json:"query"`
}

type GeoPointRequest struct {
	Lat *decimal.Decimal `json:"lat"`
	Lng *decimal.Decimal `json:"lng"`
}

func NewNavigationHandler(service *service.NavigationService, log *slog.Logger) *NavigationHandler {
	return &NavigationHandler{service: service, log: log}
}

func (h *NavigationHandler) RegisterRoutes(r chi.Router) {
	r.With(middleware.Validate[RouteRequest](h.log)).Post("/navigation/routes", h.Route)
	r.With(middleware.Validate[PlaceRequest](h.log)).Post("/navigation/places", h.ResolvePlace)
}

func (h *NavigationHandler) Route(w http.ResponseWriter, r *http.Request) {
	payload, ok := middleware.Validated[RouteRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}
	route, err := h.service.Route(r.Context(), payload.From.ToGeoPoint(), payload.To.ToGeoPoint())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"route": route})
}

func (h *NavigationHandler) ResolvePlace(w http.ResponseWriter, r *http.Request) {
	payload, ok := middleware.Validated[PlaceRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}
	point, err := h.service.ResolvePlace(r.Context(), payload.Query)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"point": point})
}

func (p RouteRequest) Validate() error {
	if err := p.From.Validate("from"); err != nil {
		return err
	}
	if err := p.To.Validate("to"); err != nil {
		return err
	}
	return nil
}

func (p PlaceRequest) Validate() error {
	return model.ValidatePlaceQuery(p.Query)
}

func (p GeoPointRequest) Validate(label string) error {
	if p.Lat == nil {
		return errors.New(label + ".lat is required")
	}
	if p.Lng == nil {
		return errors.New(label + ".lng is required")
	}
	return p.ToGeoPoint().Validate()
}

func (p GeoPointRequest) ToGeoPoint() model.GeoPoint {
	point := model.GeoPoint{}
	if p.Lat != nil {
		point.Lat = *p.Lat
	}
	if p.Lng != nil {
		point.Lng = *p.Lng
	}
	return point
}
