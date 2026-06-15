// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
	log     *slog.Logger
}

type VerifySubscriptionRequest struct {
	PurchaseToken string `json:"purchase_token"`
	ProductID     string `json:"product_id"`
}

func NewSubscriptionHandler(service *service.SubscriptionService, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{service: service, log: log}
}

func (h *SubscriptionHandler) RegisterRoutes(r chi.Router) {
	r.With(middleware.Validate[VerifySubscriptionRequest](h.log)).Post("/subscriptions/verify", h.Verify)
}

func (h *SubscriptionHandler) Verify(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	payload, ok := middleware.Validated[VerifySubscriptionRequest](r)
	if !ok {
		writeServiceError(w, service.ErrValidation)
		return
	}
	subscription, err := h.service.ActivatePremium(r.Context(), authUser.UserID, payload.PurchaseToken, payload.ProductID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subscription": subscription})
}

func (p VerifySubscriptionRequest) Validate() error {
	if strings.TrimSpace(p.PurchaseToken) == "" {
		return errors.New("purchase_token is required")
	}
	if strings.TrimSpace(p.ProductID) == "" {
		return errors.New("product_id is required")
	}
	return nil
}
