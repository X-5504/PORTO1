// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) InsertEvent(ctx context.Context, event model.Event) (*model.Event, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO events (creator_id, event_type, title, description, venue_lat, venue_lng, scheduled_at)
		VALUES ($1::uuid, $2, $3, $4, $5::numeric, $6::numeric, $7)
		RETURNING id::text, created_at
	`,
		event.CreatorID,
		event.EventType,
		event.Title,
		nullableString(event.Description),
		decimalString(event.VenueLat),
		decimalString(event.VenueLng),
		event.ScheduledAt,
	)
	if err := row.Scan(&event.ID, &event.CreatedAt); err != nil {
		return nil, err
	}
	return &event, nil
}
