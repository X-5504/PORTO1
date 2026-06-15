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
	"pgregory.net/rapid"
)

type fakeTripRepository struct {
	tx              *fakeTx
	user            *model.User
	activePremium   bool
	countByDate     int
	inserted        []*model.Trip
	topSpeedUpdates []decimal.Decimal
}

func (r *fakeTripRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	r.tx = &fakeTx{}
	return r.tx, nil
}

func (r *fakeTripRepository) GetUserForUpdate(ctx context.Context, tx pgx.Tx, userID string) (*model.User, error) {
	return r.user, nil
}

func (r *fakeTripRepository) HasActiveVerifiedSubscription(ctx context.Context, tx pgx.Tx, userID string, at time.Time) (bool, error) {
	return r.activePremium, nil
}

func (r *fakeTripRepository) CountTripsByDate(ctx context.Context, tx pgx.Tx, userID string, tripDate time.Time) (int, error) {
	return r.countByDate, nil
}

func (r *fakeTripRepository) InsertTrip(ctx context.Context, tx pgx.Tx, trip *model.Trip) (*model.Trip, error) {
	copied := *trip
	copied.ID = "trip-id"
	r.inserted = append(r.inserted, &copied)
	return &copied, nil
}

func (r *fakeTripRepository) UpdateVehicleTopSpeed(ctx context.Context, tx pgx.Tx, userID string, vehicleID string, speed decimal.Decimal) (bool, error) {
	r.topSpeedUpdates = append(r.topSpeedUpdates, speed)
	return true, nil
}

func TestTripServiceFreeTierHardQuota(t *testing.T) {
	repo := &fakeTripRepository{
		user: &model.User{ID: "00000000-0000-0000-0000-000000000001", Tier: model.TierFree},
	}
	svc := NewTripService(repo, NewAntiCheat())

	for count := 0; count < model.FreeTierDailyTripLimit; count++ {
		repo.countByDate = count
		if _, err := svc.LogTrip(context.Background(), plausibleTrip()); err != nil {
			t.Fatalf("LogTrip count=%d unexpected error: %v", count, err)
		}
	}

	repo.countByDate = model.FreeTierDailyTripLimit
	_, err := svc.LogTrip(context.Background(), plausibleTrip())
	if !errors.Is(err, ErrDailyQuotaExceeded) {
		t.Fatalf("LogTrip error = %v, want ErrDailyQuotaExceeded", err)
	}
	if got := len(repo.inserted); got != model.FreeTierDailyTripLimit {
		t.Fatalf("inserted trips = %d, want %d", got, model.FreeTierDailyTripLimit)
	}
}

func TestTripServiceFreeTierQuotaProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		count := rapid.IntRange(0, model.FreeTierDailyTripLimit+10).Draw(t, "count")
		repo := &fakeTripRepository{
			user:        &model.User{ID: "00000000-0000-0000-0000-000000000001", Tier: model.TierFree},
			countByDate: count,
		}
		svc := NewTripService(repo, NewAntiCheat())

		_, err := svc.LogTrip(context.Background(), plausibleTrip())
		if count >= model.FreeTierDailyTripLimit {
			if !errors.Is(err, ErrDailyQuotaExceeded) {
				t.Fatalf("count=%d error=%v, want ErrDailyQuotaExceeded", count, err)
			}
			if len(repo.inserted) != 0 {
				t.Fatalf("count=%d inserted trip despite quota", count)
			}
			return
		}
		if err != nil {
			t.Fatalf("count=%d unexpected error: %v", count, err)
		}
	})
}

func TestTripServicePremiumBypassesDailyQuota(t *testing.T) {
	repo := &fakeTripRepository{
		user:          &model.User{ID: "00000000-0000-0000-0000-000000000001", Tier: model.TierPremium, IsVerified: true},
		activePremium: true,
		countByDate:   500,
	}
	svc := NewTripService(repo, NewAntiCheat())

	if _, err := svc.LogTrip(context.Background(), plausibleTrip()); err != nil {
		t.Fatalf("LogTrip premium unexpected error: %v", err)
	}
	if got := len(repo.inserted); got != 1 {
		t.Fatalf("inserted trips = %d, want 1", got)
	}
}

func TestTripServiceVehicleTopSpeedMonotonicity(t *testing.T) {
	vehicleID := "00000000-0000-0000-0000-000000000099"
	repo := &fakeTripRepository{
		user: &model.User{ID: "00000000-0000-0000-0000-000000000001", Tier: model.TierFree},
	}
	svc := NewTripService(repo, NewAntiCheat())

	trip := plausibleTrip()
	trip.VehicleID = &vehicleID
	if _, err := svc.LogTrip(context.Background(), trip); err != nil {
		t.Fatalf("LogTrip non-flagged unexpected error: %v", err)
	}
	if got := len(repo.topSpeedUpdates); got != 1 {
		t.Fatalf("top speed updates = %d, want 1", got)
	}

	flagged := plausibleTrip()
	flagged.VehicleID = &vehicleID
	flagged.TopSpeedKmh = decimal.RequireFromString("501.00")
	if _, err := svc.LogTrip(context.Background(), flagged); err != nil {
		t.Fatalf("LogTrip flagged unexpected error: %v", err)
	}
	if got := len(repo.topSpeedUpdates); got != 1 {
		t.Fatalf("top speed updates after flagged trip = %d, want 1", got)
	}
}

func TestTripServicePremiumNeverQuotaExceededProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		count := rapid.IntRange(model.FreeTierDailyTripLimit, 1000).Draw(t, "count")
		repo := &fakeTripRepository{
			user:          &model.User{ID: "00000000-0000-0000-0000-000000000001", Tier: model.TierPremium, IsVerified: true},
			activePremium: true,
			countByDate:   count,
		}
		svc := NewTripService(repo, NewAntiCheat())
		_, err := svc.LogTrip(context.Background(), plausibleTrip())
		if errors.Is(err, ErrDailyQuotaExceeded) {
			t.Fatalf("premium user got ErrDailyQuotaExceeded for count=%d", count)
		}
	})
}
