// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"overtake/backend/internal/integration"
	"overtake/backend/internal/model"
)

type NavigationService struct {
	provider integration.MapsProvider
}

func NewNavigationService(provider integration.MapsProvider) *NavigationService {
	return &NavigationService{provider: provider}
}

func (s *NavigationService) Route(ctx context.Context, from model.GeoPoint, to model.GeoPoint) (*model.Route, error) {
	if s.provider == nil {
		return nil, ErrNavigationUnavailable
	}
	if err := from.Validate(); err != nil {
		return nil, fmt.Errorf("%w: origin %v", ErrValidation, err)
	}
	if err := to.Validate(); err != nil {
		return nil, fmt.Errorf("%w: destination %v", ErrValidation, err)
	}

	providerCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	route, err := s.provider.Route(providerCtx, from, to)
	if err != nil {
		return nil, mapNavigationError(err)
	}
	return route, nil
}

func (s *NavigationService) ResolvePlace(ctx context.Context, query string) (*model.GeoPoint, error) {
	if s.provider == nil {
		return nil, ErrNavigationUnavailable
	}
	if err := model.ValidatePlaceQuery(query); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	providerCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	point, err := s.provider.ResolvePlace(providerCtx, query)
	if err != nil {
		return nil, mapNavigationError(err)
	}
	return point, nil
}

func mapNavigationError(err error) error {
	switch {
	case errors.Is(err, integration.ErrNoRoute):
		return ErrNoRoute
	case errors.Is(err, integration.ErrNoPlace):
		return ErrNoPlace
	case errors.Is(err, integration.ErrPlaceSearchUnsupported):
		return ErrPlaceSearchUnsupported
	case errors.Is(err, integration.ErrProviderUnavailable):
		return ErrNavigationUnavailable
	default:
		return err
	}
}
