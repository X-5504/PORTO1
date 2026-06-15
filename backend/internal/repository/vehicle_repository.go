// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"
	"database/sql"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type VehicleRepository struct {
	pool *pgxpool.Pool
}

func NewVehicleRepository(pool *pgxpool.Pool) *VehicleRepository {
	return &VehicleRepository{pool: pool}
}

func (r *VehicleRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
}

func (r *VehicleRepository) CountByUser(ctx context.Context, tx pgx.Tx, userID string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM vehicles WHERE user_id = $1::uuid`, userID).Scan(&count)
	return count, err
}

func (r *VehicleRepository) InsertVehicle(ctx context.Context, tx pgx.Tx, vehicle model.Vehicle) (*model.Vehicle, error) {
	row := tx.QueryRow(ctx, `
		INSERT INTO vehicles (user_id, make, model, year, nickname, top_speed_kmh, is_primary)
		VALUES ($1::uuid, $2, $3, $4, $5, 0.00, $6)
		RETURNING id::text, top_speed_kmh::text, created_at, updated_at
	`, vehicle.UserID, vehicle.Make, vehicle.Model, vehicle.Year, nullableString(vehicle.Nickname), vehicle.IsPrimary)
	var topSpeed string
	if err := row.Scan(&vehicle.ID, &topSpeed, &vehicle.CreatedAt, &vehicle.UpdatedAt); err != nil {
		return nil, err
	}
	parsed, err := parseDecimal(topSpeed)
	if err != nil {
		return nil, err
	}
	vehicle.TopSpeedKmh = parsed
	return &vehicle, nil
}

func (r *VehicleRepository) ListByUser(ctx context.Context, userID string) ([]model.Vehicle, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, user_id::text, make, model, year, nickname, top_speed_kmh::text,
		       is_primary, created_at, updated_at
		FROM vehicles
		WHERE user_id = $1::uuid
		ORDER BY is_primary DESC, created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := make([]model.Vehicle, 0)
	for rows.Next() {
		vehicle, err := scanVehicle(rows)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, *vehicle)
	}
	return vehicles, rows.Err()
}

func (r *VehicleRepository) SetPrimary(ctx context.Context, tx pgx.Tx, userID string, vehicleID string) error {
	if err := r.ClearPrimary(ctx, tx, userID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE vehicles
		SET is_primary = TRUE,
		    updated_at = now()
		WHERE id = $1::uuid
		  AND user_id = $2::uuid
	`, vehicleID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *VehicleRepository) ClearPrimary(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE vehicles
		SET is_primary = FALSE,
		    updated_at = now()
		WHERE user_id = $1::uuid
	`, userID)
	return err
}

func scanVehicle(row rowScanner) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	var nickname sql.NullString
	var topSpeed string
	if err := row.Scan(
		&vehicle.ID,
		&vehicle.UserID,
		&vehicle.Make,
		&vehicle.Model,
		&vehicle.Year,
		&nickname,
		&topSpeed,
		&vehicle.IsPrimary,
		&vehicle.CreatedAt,
		&vehicle.UpdatedAt,
	); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	parsed, err := decimal.NewFromString(topSpeed)
	if err != nil {
		return nil, err
	}
	vehicle.Nickname = stringFromNull(nickname)
	vehicle.TopSpeedKmh = parsed
	return &vehicle, nil
}
