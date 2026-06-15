// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"overtake/backend/internal/model"
	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type LeaderboardHandler struct {
	service *service.LeaderboardService
	log     *slog.Logger
}

func NewLeaderboardHandler(service *service.LeaderboardService, log *slog.Logger) *LeaderboardHandler {
	return &LeaderboardHandler{service: service, log: log}
}

func (h *LeaderboardHandler) RegisterRoutes(r chi.Router) {
	r.Get("/leaderboards", h.GetLeaderboard)
}

func (h *LeaderboardHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	query := r.URL.Query()
	scope := model.LeaderboardScope(query.Get("scope"))
	if scope == "" {
		scope = model.LeaderboardScopeGlobal
	}
	period := model.LeaderboardPeriod(query.Get("period"))
	if period == "" {
		period = model.LeaderboardPeriodAllTime
	}
	friendIDs := splitIDs(query.Get("friend_ids"))
	entries, err := h.service.GetLeaderboard(r.Context(), authUser.UserID, scope, strings.TrimSpace(query.Get("scope_key")), period, friendIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func splitIDs(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}
