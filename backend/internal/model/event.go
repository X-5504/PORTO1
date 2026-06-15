// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type EventType string

const (
	EventTypeCarmeet    EventType = "carmeet"
	EventTypeStreetRace EventType = "street_race"
)

type Event struct {
	ID          string          `json:"id" db:"id"`
	CreatorID   string          `json:"creator_id" db:"creator_id"`
	EventType   EventType       `json:"event_type" db:"event_type"`
	Title       string          `json:"title" db:"title"`
	Description *string         `json:"description,omitempty" db:"description"`
	VenueLat    decimal.Decimal `json:"venue_lat" db:"venue_lat"`
	VenueLng    decimal.Decimal `json:"venue_lng" db:"venue_lng"`
	ScheduledAt time.Time       `json:"scheduled_at" db:"scheduled_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

func (e Event) Validate(now time.Time) error {
	if strings.TrimSpace(e.CreatorID) == "" {
		return errors.New("creator_id is required")
	}
	if e.EventType != EventTypeCarmeet && e.EventType != EventTypeStreetRace {
		return errors.New("event_type must be carmeet or street_race")
	}
	if l := len(strings.TrimSpace(e.Title)); l < 1 || l > 120 {
		return errors.New("title must be 1 to 120 characters")
	}
	if e.Description != nil && len(*e.Description) > 2000 {
		return errors.New("description must be at most 2000 characters")
	}
	if !between(e.VenueLat, minLatitude, maxLatitude) {
		return errors.New("venue_lat must be between -90 and 90")
	}
	if !between(e.VenueLng, minLongitude, maxLongitude) {
		return errors.New("venue_lng must be between -180 and 180")
	}
	if !e.ScheduledAt.After(now) {
		return errors.New("scheduled_at must be later than the current server time")
	}
	return nil
}
