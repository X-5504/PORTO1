// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package ws

import (
	"context"
	"log/slog"
	"time"

	"github.com/shopspring/decimal"
)

type LocationFrame struct {
	GroupID    string          `json:"group_id"`
	UserID     string          `json:"user_id"`
	Lat        decimal.Decimal `json:"lat"`
	Lng        decimal.Decimal `json:"lng"`
	SpeedKmh   decimal.Decimal `json:"speed_kmh"`
	HeadingDeg decimal.Decimal `json:"heading_deg"`
	Timestamp  int64           `json:"ts"`
}

type Hub struct {
	groups   map[string]map[*Client]struct{}
	register chan *Client
	leave    chan *Client
	inbound  chan LocationFrame
	log      *slog.Logger
}

var (
	minWSLat     = decimal.RequireFromString("-90.000000")
	maxWSLat     = decimal.RequireFromString("90.000000")
	minWSLng     = decimal.RequireFromString("-180.000000")
	maxWSLng     = decimal.RequireFromString("180.000000")
	minWSHeading = decimal.RequireFromString("0.00")
	maxWSHeading = decimal.RequireFromString("359.99")
)

func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		groups:   make(map[string]map[*Client]struct{}),
		register: make(chan *Client),
		leave:    make(chan *Client),
		inbound:  make(chan LocationFrame, 128),
		log:      log,
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			h.closeAll()
			return
		case client := <-h.register:
			h.add(client)
		case client := <-h.leave:
			h.remove(client, false)
		case frame := <-h.inbound:
			h.broadcast(frame)
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.leave <- client
}

func (h *Hub) Broadcast(frame LocationFrame) {
	h.inbound <- frame
}

func (h *Hub) add(client *Client) {
	if h.groups[client.GroupID] == nil {
		h.groups[client.GroupID] = make(map[*Client]struct{})
	}
	h.groups[client.GroupID][client] = struct{}{}
	if h.log != nil {
		h.log.Info("cruise client joined", slog.String("group_id", client.GroupID), slog.String("user_id", client.UserID))
	}
}

func (h *Hub) remove(client *Client, closeSocket bool) {
	members := h.groups[client.GroupID]
	if members == nil {
		return
	}
	if _, ok := members[client]; !ok {
		return
	}
	delete(members, client)
	client.CloseSend()
	if closeSocket {
		client.CloseSocket()
	}
	if len(members) == 0 {
		delete(h.groups, client.GroupID)
	}
	if h.log != nil {
		h.log.Info("cruise client left", slog.String("group_id", client.GroupID), slog.String("user_id", client.UserID))
	}
}

func (h *Hub) broadcast(frame LocationFrame) {
	members := h.groups[frame.GroupID]
	if members == nil {
		return
	}
	for client := range members {
		if client.UserID == frame.UserID {
			continue
		}
		select {
		case client.Send <- frame:
		default:
			if h.log != nil {
				h.log.Warn("cruise client send buffer full", slog.String("group_id", client.GroupID), slog.String("user_id", client.UserID))
			}
			h.remove(client, true)
		}
	}
}

func (h *Hub) closeAll() {
	for _, members := range h.groups {
		for client := range members {
			client.CloseSend()
			client.CloseSocket()
		}
	}
	h.groups = make(map[string]map[*Client]struct{})
}

func (f *LocationFrame) Validate() bool {
	if f.GroupID == "" || f.UserID == "" {
		return false
	}
	if f.Lat.LessThan(minWSLat) || f.Lat.GreaterThan(maxWSLat) {
		return false
	}
	if f.Lng.LessThan(minWSLng) || f.Lng.GreaterThan(maxWSLng) {
		return false
	}
	if f.SpeedKmh.LessThan(decimal.Zero) {
		return false
	}
	if f.HeadingDeg.LessThan(minWSHeading) || f.HeadingDeg.GreaterThan(maxWSHeading) {
		return false
	}
	if f.Timestamp == 0 {
		f.Timestamp = time.Now().UTC().UnixMilli()
	}
	return true
}
