// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"fmt"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/repository"
)

type EventService struct {
	repo          eventRepository
	subscriptions premiumChecker
	now           func() time.Time
}

type eventRepository interface {
	InsertEvent(ctx context.Context, event model.Event) (*model.Event, error)
}

type premiumChecker interface {
	IsPremiumActive(ctx context.Context, userID string) (bool, error)
}

func NewEventService(repo eventRepository, subscriptions premiumChecker) *EventService {
	return &EventService{repo: repo, subscriptions: subscriptions, now: time.Now}
}

var _ eventRepository = (*repository.EventRepository)(nil)
var _ premiumChecker = (*SubscriptionService)(nil)

func (s *EventService) CreateEvent(ctx context.Context, event model.Event) (*model.Event, error) {
	if err := event.Validate(s.now().UTC()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if s.subscriptions == nil {
		return nil, ErrPremiumRequired
	}
	active, err := s.subscriptions.IsPremiumActive(ctx, event.CreatorID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, ErrPremiumRequired
	}
	return s.repo.InsertEvent(ctx, event)
}
