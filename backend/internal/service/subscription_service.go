// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"overtake/backend/internal/integration"
	"overtake/backend/internal/model"
	"overtake/backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type SubscriptionService struct {
	repo        subscriptionRepository
	verifier    integration.ReceiptVerifier
	packageName string
	now         func() time.Time
}

type subscriptionRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	FindByPurchaseToken(ctx context.Context, tx pgx.Tx, purchaseToken string) (*model.Subscription, error)
	DeactivateCurrentEntitlements(ctx context.Context, tx pgx.Tx, userID string) error
	InsertSubscription(ctx context.Context, tx pgx.Tx, sub model.Subscription) (*model.Subscription, error)
	SetUserPremium(ctx context.Context, tx pgx.Tx, userID string) error
	IsPremiumActive(ctx context.Context, userID string, at time.Time) (bool, error)
}

func NewSubscriptionService(repo subscriptionRepository, verifier integration.ReceiptVerifier, packageName string) *SubscriptionService {
	return &SubscriptionService{
		repo:        repo,
		verifier:    verifier,
		packageName: packageName,
		now:         time.Now,
	}
}

var _ subscriptionRepository = (*repository.SubscriptionRepository)(nil)

func (s *SubscriptionService) ActivatePremium(ctx context.Context, userID string, purchaseToken string, productID string) (*model.Subscription, error) {
	if userID == "" || purchaseToken == "" || productID == "" {
		return nil, fmt.Errorf("%w: user_id, purchase_token, and product_id are required", ErrValidation)
	}
	if s.verifier == nil {
		return nil, ErrVerificationUnavailable
	}

	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	receipt, err := s.verifier.VerifyPurchase(verifyCtx, s.packageName, productID, purchaseToken)
	if err != nil {
		switch {
		case errors.Is(err, integration.ErrInvalidReceipt):
			return nil, ErrInvalidReceipt
		case errors.Is(err, integration.ErrVerificationUnavailable):
			return nil, ErrVerificationUnavailable
		default:
			return nil, err
		}
	}
	if receipt == nil {
		return nil, ErrInvalidReceipt
	}
	if receipt.PurchaseToken == "" {
		receipt.PurchaseToken = purchaseToken
	}
	if receipt.ProductID == "" {
		receipt.ProductID = productID
	}

	now := s.now().UTC()
	if !receipt.ExpiresAt.After(now) {
		return nil, ErrExpiredReceipt
	}
	if err := receipt.Validate(now); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidReceipt, err)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	existing, err := s.repo.FindByPurchaseToken(ctx, tx, receipt.PurchaseToken)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrDuplicateReceipt
	}
	if err := s.repo.DeactivateCurrentEntitlements(ctx, tx, userID); err != nil {
		return nil, err
	}

	subscription := model.Subscription{
		UserID:         userID,
		Platform:       "google_play",
		PurchaseToken:  receipt.PurchaseToken,
		ProductID:      receipt.ProductID,
		Price:          receipt.Price,
		CurrencyCode:   receipt.CurrencyCode,
		Status:         receipt.Status,
		StartedAt:      receipt.StartedAt,
		ExpiresAt:      receipt.ExpiresAt,
		LastVerifiedAt: now,
	}
	inserted, err := s.repo.InsertSubscription(ctx, tx, subscription)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetUserPremium(ctx, tx, userID); err != nil {
		if repositoryErrorIsNoRows(err) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return inserted, nil
}

func (s *SubscriptionService) IsPremiumActive(ctx context.Context, userID string) (bool, error) {
	if userID == "" {
		return false, fmt.Errorf("%w: user_id is required", ErrValidation)
	}
	return s.repo.IsPremiumActive(ctx, userID, s.now().UTC())
}
