// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"context"
	"time"

	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
}

func (r *SubscriptionRepository) FindByPurchaseToken(ctx context.Context, tx pgx.Tx, purchaseToken string) (*model.Subscription, error) {
	row := tx.QueryRow(ctx, `
		SELECT id::text, user_id::text, platform, purchase_token, product_id, price::text,
		       currency_code, status, started_at, expires_at, last_verified_at, created_at, updated_at
		FROM subscriptions
		WHERE purchase_token = $1
		FOR UPDATE
	`, purchaseToken)
	return scanSubscription(row)
}

func (r *SubscriptionRepository) DeactivateCurrentEntitlements(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE subscriptions
		SET status = 'canceled',
		    updated_at = now()
		WHERE user_id = $1::uuid
		  AND status IN ('active', 'grace')
	`, userID)
	return err
}

func (r *SubscriptionRepository) InsertSubscription(ctx context.Context, tx pgx.Tx, sub model.Subscription) (*model.Subscription, error) {
	row := tx.QueryRow(ctx, `
		INSERT INTO subscriptions (
			user_id, platform, purchase_token, product_id, price, currency_code,
			status, started_at, expires_at, last_verified_at
		)
		VALUES ($1::uuid, $2, $3, $4, $5::numeric, $6, $7, $8, $9, $10)
		RETURNING id::text, created_at, updated_at
	`,
		sub.UserID,
		sub.Platform,
		sub.PurchaseToken,
		sub.ProductID,
		decimalString(sub.Price),
		sub.CurrencyCode,
		sub.Status,
		sub.StartedAt,
		sub.ExpiresAt,
		sub.LastVerifiedAt,
	)
	if err := row.Scan(&sub.ID, &sub.CreatedAt, &sub.UpdatedAt); err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepository) SetUserPremium(ctx context.Context, tx pgx.Tx, userID string) error {
	tag, err := tx.Exec(ctx, `
		UPDATE users
		SET tier = 'premium',
		    is_verified = TRUE,
		    updated_at = now()
		WHERE id = $1::uuid
	`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *SubscriptionRepository) IsPremiumActive(ctx context.Context, userID string, at time.Time) (bool, error) {
	var active bool
	err := r.pool.QueryRow(ctx, `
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

func scanSubscription(row rowScanner) (*model.Subscription, error) {
	var sub model.Subscription
	var price string
	if err := row.Scan(
		&sub.ID,
		&sub.UserID,
		&sub.Platform,
		&sub.PurchaseToken,
		&sub.ProductID,
		&price,
		&sub.CurrencyCode,
		&sub.Status,
		&sub.StartedAt,
		&sub.ExpiresAt,
		&sub.LastVerifiedAt,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	); err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	parsed, err := parseDecimal(price)
	if err != nil {
		return nil, err
	}
	sub.Price = parsed
	return &sub, nil
}
