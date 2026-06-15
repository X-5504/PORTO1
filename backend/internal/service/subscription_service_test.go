// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"overtake/backend/internal/integration"
	"overtake/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"pgregory.net/rapid"
)

type fakeSubscriptionRepository struct {
	tx                  *fakeTx
	existing            *model.Subscription
	inserted            *model.Subscription
	premiumUserID       string
	deactivatedUserID   string
	activePremiumByUser map[string]bool
}

func (r *fakeSubscriptionRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	r.tx = &fakeTx{}
	return r.tx, nil
}

func (r *fakeSubscriptionRepository) FindByPurchaseToken(ctx context.Context, tx pgx.Tx, purchaseToken string) (*model.Subscription, error) {
	return r.existing, nil
}

func (r *fakeSubscriptionRepository) DeactivateCurrentEntitlements(ctx context.Context, tx pgx.Tx, userID string) error {
	r.deactivatedUserID = userID
	return nil
}

func (r *fakeSubscriptionRepository) InsertSubscription(ctx context.Context, tx pgx.Tx, sub model.Subscription) (*model.Subscription, error) {
	sub.ID = "subscription-id"
	r.inserted = &sub
	return &sub, nil
}

func (r *fakeSubscriptionRepository) SetUserPremium(ctx context.Context, tx pgx.Tx, userID string) error {
	r.premiumUserID = userID
	return nil
}

func (r *fakeSubscriptionRepository) IsPremiumActive(ctx context.Context, userID string, at time.Time) (bool, error) {
	return r.activePremiumByUser[userID], nil
}

type fakeReceiptVerifier struct {
	receipt *model.VerifiedReceipt
	err     error
	calls   int
}

func (v *fakeReceiptVerifier) VerifyPurchase(ctx context.Context, packageName string, productID string, purchaseToken string) (*model.VerifiedReceipt, error) {
	v.calls++
	return v.receipt, v.err
}

func TestSubscriptionServiceActivatePremiumValidReceipt(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	repo := &fakeSubscriptionRepository{}
	verifier := &fakeReceiptVerifier{receipt: validReceipt(now)}
	svc := NewSubscriptionService(repo, verifier, "com.overtake")
	svc.now = func() time.Time { return now }

	subscription, err := svc.ActivatePremium(context.Background(), "user-id", "token", "premium_monthly")
	if err != nil {
		t.Fatalf("ActivatePremium unexpected error: %v", err)
	}
	if subscription == nil || subscription.ID == "" {
		t.Fatal("expected persisted subscription")
	}
	if repo.premiumUserID != "user-id" {
		t.Fatalf("premium user = %q, want user-id", repo.premiumUserID)
	}
	if repo.deactivatedUserID != "user-id" {
		t.Fatalf("deactivated user = %q, want user-id", repo.deactivatedUserID)
	}
}

func TestSubscriptionServiceRejectsInvalidExpiredAndDuplicateReceipts(t *testing.T) {
	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		repo     *fakeSubscriptionRepository
		verifier *fakeReceiptVerifier
		want     error
	}{
		{
			name:     "invalid receipt",
			repo:     &fakeSubscriptionRepository{},
			verifier: &fakeReceiptVerifier{err: integration.ErrInvalidReceipt},
			want:     ErrInvalidReceipt,
		},
		{
			name:     "expired receipt",
			repo:     &fakeSubscriptionRepository{},
			verifier: &fakeReceiptVerifier{receipt: expiredReceipt(now)},
			want:     ErrExpiredReceipt,
		},
		{
			name:     "duplicate receipt",
			repo:     &fakeSubscriptionRepository{existing: &model.Subscription{ID: "existing"}},
			verifier: &fakeReceiptVerifier{receipt: validReceipt(now)},
			want:     ErrDuplicateReceipt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSubscriptionService(tt.repo, tt.verifier, "com.overtake")
			svc.now = func() time.Time { return now }

			_, err := svc.ActivatePremium(context.Background(), "user-id", "token", "premium_monthly")
			if !errors.Is(err, tt.want) {
				t.Fatalf("ActivatePremium error = %v, want %v", err, tt.want)
			}
			if tt.repo.premiumUserID != "" {
				t.Fatalf("premium granted unexpectedly to %s", tt.repo.premiumUserID)
			}
		})
	}
}

func TestSubscriptionServicePremiumGatingProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		active := rapid.Bool().Draw(t, "active")
		repo := &fakeSubscriptionRepository{activePremiumByUser: map[string]bool{"user-id": active}}
		svc := NewSubscriptionService(repo, nil, "com.overtake")

		got, err := svc.IsPremiumActive(context.Background(), "user-id")
		if err != nil {
			t.Fatalf("IsPremiumActive unexpected error: %v", err)
		}
		if got != active {
			t.Fatalf("IsPremiumActive = %v, want %v", got, active)
		}
	})
}

func validReceipt(now time.Time) *model.VerifiedReceipt {
	return &model.VerifiedReceipt{
		PurchaseToken: "token",
		ProductID:     "premium_monthly",
		Price:         decimal.RequireFromString("5.99"),
		CurrencyCode:  "USD",
		Status:        model.SubscriptionActive,
		StartedAt:     now.Add(-time.Hour),
		ExpiresAt:     now.Add(30 * 24 * time.Hour),
	}
}

func expiredReceipt(now time.Time) *model.VerifiedReceipt {
	receipt := validReceipt(now)
	receipt.ExpiresAt = now.Add(-time.Second)
	return receipt
}
