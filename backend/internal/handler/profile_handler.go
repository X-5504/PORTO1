// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"log/slog"
	"net/http"

	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/repository"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type ProfileHandler struct {
	users *repository.UserRepository
	log   *slog.Logger
}

func NewProfileHandler(users *repository.UserRepository, log *slog.Logger) *ProfileHandler {
	return &ProfileHandler{users: users, log: log}
}

func (h *ProfileHandler) RegisterRoutes(r chi.Router) {
	r.Get("/profile/me", h.GetMe)
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	user, err := h.users.GetByID(r.Context(), authUser.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if user == nil {
		writeServiceError(w, service.ErrUserNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}
