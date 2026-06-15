// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LeaderboardRepository struct {
	pool *pgxpool.Pool
}

func NewLeaderboardRepository(pool *pgxpool.Pool) *LeaderboardRepository {
	return &LeaderboardRepository{pool: pool}
}

func (r *LeaderboardRepository) Rebuild(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod, friendIDs []string, at time.Time) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		DELETE FROM leaderboards
		WHERE scope = $1
		  AND scope_key = $2
		  AND period = $3
	`, scope, scopeKey, period); err != nil {
		return err
	}

	filters := []string{"t.is_flagged = FALSE"}
	args := []any{scope, scopeKey, period, at}

	if scope == model.LeaderboardScopeLocal {
		args = append(args, scopeKey)
		idx := len(args)
		filters = append(filters, fmt.Sprintf("(lower(u.home_city) = lower($%d) OR lower(u.home_region) = lower($%d))", idx, idx))
	}

	if scope == model.LeaderboardScopeFriends {
		if len(friendIDs) == 0 {
			filters = append(filters, "FALSE")
		} else {
			placeholders := make([]string, len(friendIDs))
			for i, id := range friendIDs {
				args = append(args, id)
				placeholders[i] = fmt.Sprintf("$%d::uuid", len(args))
			}
			filters = append(filters, "t.user_id IN ("+strings.Join(placeholders, ", ")+")")
		}
	}

	switch period {
	case model.LeaderboardPeriodDaily:
		args = append(args, model.DeriveTripDate(at))
		filters = append(filters, fmt.Sprintf("t.trip_date = $%d::date", len(args)))
	case model.LeaderboardPeriodWeekly:
		args = append(args, model.DeriveTripDate(at).AddDate(0, 0, -6))
		filters = append(filters, fmt.Sprintf("t.trip_date >= $%d::date", len(args)))
	}

	query := fmt.Sprintf(`
		WITH source AS (
			SELECT t.user_id,
			       MAX(t.top_speed_kmh) AS best_top_speed_kmh,
			       SUM(t.distance_km) AS total_distance_km,
			       bool_or(u.is_verified) AS is_verified
			FROM trips t
			JOIN users u ON u.id = t.user_id
			WHERE %s
			GROUP BY t.user_id
		), ranked AS (
			SELECT user_id,
			       best_top_speed_kmh,
			       total_distance_km,
			       is_verified,
			       dense_rank() OVER (ORDER BY best_top_speed_kmh DESC, total_distance_km DESC) AS dense_rank
			FROM source
		)
		INSERT INTO leaderboards (
			scope, scope_key, period, user_id, best_top_speed_kmh,
			total_distance_km, rank, is_verified, computed_at
		)
		SELECT $1, $2, $3, user_id, best_top_speed_kmh,
		       total_distance_km, dense_rank, is_verified, $4
		FROM ranked
		ORDER BY best_top_speed_kmh DESC, total_distance_km DESC, user_id ASC
		LIMIT 100
		ON CONFLICT (scope, scope_key, period, user_id)
		DO UPDATE SET
			best_top_speed_kmh = EXCLUDED.best_top_speed_kmh,
			total_distance_km = EXCLUDED.total_distance_km,
			rank = EXCLUDED.rank,
			is_verified = EXCLUDED.is_verified,
			computed_at = EXCLUDED.computed_at
	`, strings.Join(filters, " AND "))
	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *LeaderboardRepository) List(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod) ([]model.LeaderboardEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, scope, scope_key, period, user_id::text, best_top_speed_kmh::text,
		       total_distance_km::text, rank, is_verified, computed_at
		FROM leaderboards
		WHERE scope = $1
		  AND scope_key = $2
		  AND period = $3
		ORDER BY rank ASC, best_top_speed_kmh DESC, total_distance_km DESC, user_id ASC
		LIMIT 100
	`, scope, scopeKey, period)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]model.LeaderboardEntry, 0)
	for rows.Next() {
		entry, err := scanLeaderboardEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *entry)
	}
	return entries, rows.Err()
}

func scanLeaderboardEntry(row rowScanner) (*model.LeaderboardEntry, error) {
	var entry model.LeaderboardEntry
	var bestSpeed, totalDistance string
	if err := row.Scan(
		&entry.ID,
		&entry.Scope,
		&entry.ScopeKey,
		&entry.Period,
		&entry.UserID,
		&bestSpeed,
		&totalDistance,
		&entry.Rank,
		&entry.IsVerified,
		&entry.ComputedAt,
	); err != nil {
		return nil, err
	}
	parsedBest, err := parseDecimal(bestSpeed)
	if err != nil {
		return nil, err
	}
	parsedDistance, err := parseDecimal(totalDistance)
	if err != nil {
		return nil, err
	}
	entry.BestTopSpeedKmh = parsedBest
	entry.TotalDistanceKm = parsedDistance
	return &entry, nil
}
