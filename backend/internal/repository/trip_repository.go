// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"
	"time"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type TripRepository struct {
	pool *pgxpool.Pool
}

func NewTripRepository(pool *pgxpool.Pool) *TripRepository {
	return &TripRepository{pool: pool}
}

func (r *TripRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
}

func (r *TripRepository) GetUserForUpdate(ctx context.Context, tx pgx.Tx, userID string) (*model.User, error) {
	row := tx.QueryRow(ctx, `
		SELECT id::text, username, email::text, password_hash, display_name, is_verified,
		       tier, home_city, home_region, created_at, updated_at
		FROM users
		WHERE id = $1::uuid
		FOR UPDATE
	`, userID)
	return scanUser(row)
}

func (r *TripRepository) HasActiveVerifiedSubscription(ctx context.Context, tx pgx.Tx, userID string, at time.Time) (bool, error) {
	var active bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM users u
			JOIN subscriptions s ON s.user_id = u.id
			WHERE u.id = $1::uuid
			  AND u.tier = 'premium'
			  AND u.is_verified = TRUE
			  AND s.status IN ('active', 'grace')
			  AND s.expires_at > $2
		)
	`, userID, at).Scan(&active)
	return active, err
}

func (r *TripRepository) CountTripsByDate(ctx context.Context, tx pgx.Tx, userID string, tripDate time.Time) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT count(*)
		FROM trips
		WHERE user_id = $1::uuid
		  AND trip_date = $2::date
	`, userID, tripDate).Scan(&count)
	return count, err
}

func (r *TripRepository) InsertTrip(ctx context.Context, tx pgx.Tx, trip *model.Trip) (*model.Trip, error) {
	if trip.TripDate.IsZero() {
		trip.TripDate = model.DeriveTripDate(trip.StartedAt)
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO trips (
			user_id, vehicle_id, started_at, ended_at, distance_km, avg_speed_kmh,
			top_speed_kmh, fuel_economy_kmpl, start_lat, start_lng, end_lat, end_lng,
			is_flagged, trip_date
		)
		VALUES (
			$1::uuid, $2::uuid, $3, $4, $5::numeric, $6::numeric,
			$7::numeric, $8::numeric, $9::numeric, $10::numeric, $11::numeric,
			$12::numeric, $13, $14::date
		)
		RETURNING id::text, created_at
	`,
		trip.UserID,
		nullableString(trip.VehicleID),
		trip.StartedAt,
		trip.EndedAt,
		decimalString(trip.DistanceKm),
		decimalString(trip.AvgSpeedKmh),
		decimalString(trip.TopSpeedKmh),
		decimalString(trip.FuelEconomyKmpl),
		nullableDecimalString(trip.StartLat),
		nullableDecimalString(trip.StartLng),
		nullableDecimalString(trip.EndLat),
		nullableDecimalString(trip.EndLng),
		trip.IsFlagged,
		trip.TripDate,
	)
	if err := row.Scan(&trip.ID, &trip.CreatedAt); err != nil {
		return nil, err
	}
	return trip, nil
}

func (r *TripRepository) UpdateVehicleTopSpeed(ctx context.Context, tx pgx.Tx, userID string, vehicleID string, speed decimal.Decimal) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE vehicles
		SET top_speed_kmh = $3::numeric,
		    updated_at = now()
		WHERE id = $1::uuid
		  AND user_id = $2::uuid
		  AND top_speed_kmh < $3::numeric
		  AND $3::numeric <= 500.00
	`, vehicleID, userID, decimalString(speed))
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
