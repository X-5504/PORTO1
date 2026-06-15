// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type fakeGarageRepository struct {
	tx              *fakeTx
	count           int
	clearCalls      int
	setPrimaryID    string
	vehicles        []model.Vehicle
	setPrimaryError error
}

func (r *fakeGarageRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	r.tx = &fakeTx{}
	return r.tx, nil
}

func (r *fakeGarageRepository) CountByUser(ctx context.Context, tx pgx.Tx, userID string) (int, error) {
	return r.count, nil
}

func (r *fakeGarageRepository) InsertVehicle(ctx context.Context, tx pgx.Tx, vehicle model.Vehicle) (*model.Vehicle, error) {
	vehicle.ID = "vehicle-id"
	vehicle.TopSpeedKmh = decimal.Zero
	r.vehicles = append(r.vehicles, vehicle)
	return &vehicle, nil
}

func (r *fakeGarageRepository) ListByUser(ctx context.Context, userID string) ([]model.Vehicle, error) {
	return r.vehicles, nil
}

func (r *fakeGarageRepository) SetPrimary(ctx context.Context, tx pgx.Tx, userID string, vehicleID string) error {
	r.setPrimaryID = vehicleID
	return r.setPrimaryError
}

func (r *fakeGarageRepository) ClearPrimary(ctx context.Context, tx pgx.Tx, userID string) error {
	r.clearCalls++
	return nil
}

func TestGarageServiceAddFirstVehicleAsPrimary(t *testing.T) {
	repo := &fakeGarageRepository{count: 0}
	svc := NewGarageService(repo)
	svc.now = func() time.Time { return time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC) }

	vehicle, err := svc.AddVehicle(context.Background(), validVehicle())
	if err != nil {
		t.Fatalf("AddVehicle unexpected error: %v", err)
	}
	if !vehicle.IsPrimary {
		t.Fatal("first vehicle should be primary")
	}
	if repo.clearCalls != 1 {
		t.Fatalf("clear primary calls = %d, want 1", repo.clearCalls)
	}
}

func TestGarageServiceVehicleLimit(t *testing.T) {
	repo := &fakeGarageRepository{count: model.MaxVehiclesPerUser}
	svc := NewGarageService(repo)
	svc.now = func() time.Time { return time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC) }

	_, err := svc.AddVehicle(context.Background(), validVehicle())
	if !errors.Is(err, ErrVehicleLimitExceeded) {
		t.Fatalf("AddVehicle error = %v, want ErrVehicleLimitExceeded", err)
	}
}

func TestGarageServiceSetPrimaryMapsMissingVehicle(t *testing.T) {
	repo := &fakeGarageRepository{setPrimaryError: pgx.ErrNoRows}
	svc := NewGarageService(repo)

	err := svc.SetPrimary(context.Background(), "user-id", "missing-vehicle")
	if !errors.Is(err, ErrVehicleNotFound) {
		t.Fatalf("SetPrimary error = %v, want ErrVehicleNotFound", err)
	}
}

func TestGarageServiceListGarageReturnsTopSpeedRecords(t *testing.T) {
	repo := &fakeGarageRepository{vehicles: []model.Vehicle{{
		ID:          "vehicle-id",
		UserID:      "user-id",
		Make:        "Toyota",
		Model:       "Supra",
		Year:        1998,
		TopSpeedKmh: decimal.RequireFromString("245.50"),
		IsPrimary:   true,
	}}}
	svc := NewGarageService(repo)

	vehicles, err := svc.ListGarage(context.Background(), "user-id")
	if err != nil {
		t.Fatalf("ListGarage unexpected error: %v", err)
	}
	if got := vehicles[0].TopSpeedKmh.StringFixed(2); got != "245.50" {
		t.Fatalf("top speed = %s, want 245.50", got)
	}
}

func validVehicle() model.Vehicle {
	return model.Vehicle{
		UserID: "user-id",
		Make:   "Toyota",
		Model:  "Supra",
		Year:   1998,
	}
}
