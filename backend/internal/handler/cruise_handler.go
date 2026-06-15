// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"log/slog"
	"net/http"

	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/service"
	cruisews "overtake/backend/internal/ws"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

type CruiseHandler struct {
	hub           *cruisews.Hub
	subscriptions *service.SubscriptionService
	log           *slog.Logger
	upgrader      websocket.Upgrader
}

func NewCruiseHandler(hub *cruisews.Hub, subscriptions *service.SubscriptionService, log *slog.Logger) *CruiseHandler {
	return &CruiseHandler{
		hub:           hub,
		subscriptions: subscriptions,
		log:           log,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				return origin == "" || r.Host == r.URL.Host || origin == "https://"+r.Host || origin == "http://"+r.Host
			},
		},
	}
}

func (h *CruiseHandler) RegisterRoutes(r chi.Router) {
	r.Get("/cruise/{group_id}", h.Connect)
}

func (h *CruiseHandler) Connect(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.CurrentUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]map[string]string{"error": {"code": "unauthorized", "message": "valid bearer token required"}})
		return
	}
	groupID := chi.URLParam(r, "group_id")
	if groupID == "" {
		writeServiceError(w, service.ErrValidation)
		return
	}
	active, err := h.subscriptions.IsPremiumActive(r.Context(), authUser.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if !active {
		writeServiceError(w, service.ErrPremiumRequired)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		if h.log != nil {
			h.log.Warn("cruise upgrade failed", slog.String("error", err.Error()))
		}
		return
	}
	client := cruisews.NewClient(h.hub, conn, authUser.UserID, groupID, h.log)
	h.hub.Register(client)
	go client.WritePump()
	go client.ReadPump()
}
