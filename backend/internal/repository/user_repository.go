// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"
	"database/sql"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) GetByID(ctx context.Context, userID string) (*model.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id::text, username, email::text, password_hash, display_name, is_verified,
		       tier, home_city, home_region, created_at, updated_at
		FROM users
		WHERE id = $1::uuid
	`, userID)
	return scanUser(row)
}

func scanUser(row rowScanner) (*model.User, error) {
	var user model.User
	var displayName, homeCity, homeRegion sql.NullString
	if err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&displayName,
		&user.IsVerified,
		&user.Tier,
		&homeCity,
		&homeRegion,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	user.DisplayName = stringFromNull(displayName)
	user.HomeCity = stringFromNull(homeCity)
	user.HomeRegion = stringFromNull(homeRegion)
	return &user, nil
}
