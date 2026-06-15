// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
	"pgregory.net/rapid"
)

type fakeEventRepository struct {
	inserted []model.Event
}

func (r *fakeEventRepository) InsertEvent(ctx context.Context, event model.Event) (*model.Event, error) {
	event.ID = "event-id"
	r.inserted = append(r.inserted, event)
	return &event, nil
}

type fakePremiumChecker struct {
	active bool
	err    error
}

func (c fakePremiumChecker) IsPremiumActive(ctx context.Context, userID string) (bool, error) {
	return c.active, c.err
}

func TestEventServicePremiumGate(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	repo := &fakeEventRepository{}
	svc := NewEventService(repo, fakePremiumChecker{active: false})
	svc.now = func() time.Time { return now }

	_, err := svc.CreateEvent(context.Background(), validEvent(now))
	if !errors.Is(err, ErrPremiumRequired) {
		t.Fatalf("CreateEvent error = %v, want ErrPremiumRequired", err)
	}
	if len(repo.inserted) != 0 {
		t.Fatal("event inserted for non-premium user")
	}

	svc = NewEventService(repo, fakePremiumChecker{active: true})
	svc.now = func() time.Time { return now }
	inserted, err := svc.CreateEvent(context.Background(), validEvent(now))
	if err != nil {
		t.Fatalf("CreateEvent premium unexpected error: %v", err)
	}
	if inserted.ID == "" || len(repo.inserted) != 1 {
		t.Fatal("premium event was not inserted")
	}
}

func TestEventServicePremiumGateProperty(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	rapid.Check(t, func(t *rapid.T) {
		active := rapid.Bool().Draw(t, "active")
		repo := &fakeEventRepository{}
		svc := NewEventService(repo, fakePremiumChecker{active: active})
		svc.now = func() time.Time { return now }

		_, err := svc.CreateEvent(context.Background(), validEvent(now))
		if active && err != nil {
			t.Fatalf("premium user rejected: %v", err)
		}
		if !active && !errors.Is(err, ErrPremiumRequired) {
			t.Fatalf("free user error = %v, want ErrPremiumRequired", err)
		}
	})
}

func validEvent(now time.Time) model.Event {
	return model.Event{
		CreatorID:   "user-id",
		EventType:   model.EventTypeCarmeet,
		Title:       "Night Meet",
		VenueLat:    decimal.RequireFromString("-6.208750"),
		VenueLng:    decimal.RequireFromString("106.845627"),
		ScheduledAt: now.Add(24 * time.Hour),
	}
}
