// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type GarageService struct {
	repo garageRepository
	now  func() time.Time
}

type garageRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	CountByUser(ctx context.Context, tx pgx.Tx, userID string) (int, error)
	InsertVehicle(ctx context.Context, tx pgx.Tx, vehicle model.Vehicle) (*model.Vehicle, error)
	ListByUser(ctx context.Context, userID string) ([]model.Vehicle, error)
	SetPrimary(ctx context.Context, tx pgx.Tx, userID string, vehicleID string) error
	ClearPrimary(ctx context.Context, tx pgx.Tx, userID string) error
}

func NewGarageService(repo garageRepository) *GarageService {
	return &GarageService{repo: repo, now: time.Now}
}

var _ garageRepository = (*repository.VehicleRepository)(nil)

func (s *GarageService) AddVehicle(ctx context.Context, vehicle model.Vehicle) (*model.Vehicle, error) {
	if err := vehicle.Validate(s.now()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	count, err := s.repo.CountByUser(ctx, tx, vehicle.UserID)
	if err != nil {
		return nil, err
	}
	if count >= model.MaxVehiclesPerUser {
		return nil, ErrVehicleLimitExceeded
	}
	if count == 0 {
		vehicle.IsPrimary = true
	}
	if vehicle.IsPrimary {
		if err := s.repo.ClearPrimary(ctx, tx, vehicle.UserID); err != nil {
			return nil, err
		}
	}

	inserted, err := s.repo.InsertVehicle(ctx, tx, vehicle)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inserted, nil
}

func (s *GarageService) ListGarage(ctx context.Context, userID string) ([]model.Vehicle, error) {
	if userID == "" {
		return nil, fmt.Errorf("%w: user_id is required", ErrValidation)
	}
	return s.repo.ListByUser(ctx, userID)
}

func (s *GarageService) SetPrimary(ctx context.Context, userID string, vehicleID string) error {
	if userID == "" || vehicleID == "" {
		return fmt.Errorf("%w: user_id and vehicle_id are required", ErrValidation)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := s.repo.SetPrimary(ctx, tx, userID, vehicleID); err != nil {
		if repositoryErrorIsNoRows(err) {
			return ErrVehicleNotFound
		}
		return err
	}
	return tx.Commit(ctx)
}

func repositoryErrorIsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
