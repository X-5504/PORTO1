// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"fmt"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type TripService struct {
	repo      tripRepository
	antiCheat *AntiCheat
	now       func() time.Time
}

type tripRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	GetUserForUpdate(ctx context.Context, tx pgx.Tx, userID string) (*model.User, error)
	HasActiveVerifiedSubscription(ctx context.Context, tx pgx.Tx, userID string, at time.Time) (bool, error)
	CountTripsByDate(ctx context.Context, tx pgx.Tx, userID string, tripDate time.Time) (int, error)
	InsertTrip(ctx context.Context, tx pgx.Tx, trip *model.Trip) (*model.Trip, error)
	UpdateVehicleTopSpeed(ctx context.Context, tx pgx.Tx, userID string, vehicleID string, speed decimal.Decimal) (bool, error)
}

func NewTripService(repo tripRepository, antiCheat *AntiCheat) *TripService {
	return &TripService{
		repo:      repo,
		antiCheat: antiCheat,
		now:       time.Now,
	}
}

var _ tripRepository = (*repository.TripRepository)(nil)

func (s *TripService) LogTrip(ctx context.Context, trip *model.Trip) (*model.Trip, error) {
	if err := trip.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	user, err := s.repo.GetUserForUpdate(ctx, tx, trip.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	activePremium, err := s.repo.HasActiveVerifiedSubscription(ctx, tx, user.ID, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if !(user.Tier == model.TierPremium && user.IsVerified && activePremium) {
		count, err := s.repo.CountTripsByDate(ctx, tx, user.ID, trip.TripDate)
		if err != nil {
			return nil, err
		}
		if count >= model.FreeTierDailyTripLimit {
			return nil, ErrDailyQuotaExceeded
		}
	}

	trip.IsFlagged = s.antiCheat.Inspect(trip) == VerdictReject
	inserted, err := s.repo.InsertTrip(ctx, tx, trip)
	if err != nil {
		return nil, err
	}

	if !inserted.IsFlagged && inserted.VehicleID != nil {
		if _, err := s.repo.UpdateVehicleTopSpeed(ctx, tx, inserted.UserID, *inserted.VehicleID, inserted.TopSpeedKmh); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inserted, nil
}
