// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

type ReceiptVerifier interface {
	VerifyPurchase(ctx context.Context, packageName string, productID string, purchaseToken string) (*model.VerifiedReceipt, error)
}

type PlayBillingClient struct {
	service *androidpublisher.Service
	log     *slog.Logger
	now     func() time.Time
}

func NewPlayBillingClient(ctx context.Context, credentialsFile string, log *slog.Logger) (*PlayBillingClient, error) {
	opts := []option.ClientOption{}
	if credentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(credentialsFile))
	}
	service, err := androidpublisher.NewService(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return &PlayBillingClient{service: service, log: log, now: time.Now}, nil
}

func (c *PlayBillingClient) VerifyPurchase(ctx context.Context, packageName string, productID string, purchaseToken string) (*model.VerifiedReceipt, error) {
	if packageName == "" || productID == "" || purchaseToken == "" {
		return nil, ErrInvalidReceipt
	}
	purchase, err := c.service.Purchases.Subscriptions.Get(packageName, productID, purchaseToken).Context(ctx).Do()
	if err != nil {
		if isGoogleInvalidReceipt(err) {
			return nil, ErrInvalidReceipt
		}
		if c.log != nil {
			c.log.Warn("google play verification unavailable", slog.String("error", err.Error()))
		}
		return nil, ErrVerificationUnavailable
	}

	now := c.now().UTC()
	startedAt := millisToTime(purchase.StartTimeMillis)
	if startedAt.IsZero() {
		startedAt = now
	}
	expiresAt := millisToTime(purchase.ExpiryTimeMillis)
	status := model.SubscriptionActive
	if !expiresAt.After(now) {
		status = model.SubscriptionExpired
	}
	if purchase.PaymentState != nil && *purchase.PaymentState == 0 && expiresAt.After(now) {
		status = model.SubscriptionPending
	}

	price := decimal.NewFromInt(purchase.PriceAmountMicros).Div(decimal.NewFromInt(1_000_000)).Round(2)
	currency := purchase.PriceCurrencyCode
	if currency == "" {
		currency = "USD"
	}
	return &model.VerifiedReceipt{
		PurchaseToken: purchaseToken,
		ProductID:     productID,
		Price:         price,
		CurrencyCode:  currency,
		Status:        status,
		StartedAt:     startedAt,
		ExpiresAt:     expiresAt,
	}, nil
}

type UnavailableReceiptVerifier struct {
	Reason string
}

func (v UnavailableReceiptVerifier) VerifyPurchase(ctx context.Context, packageName string, productID string, purchaseToken string) (*model.VerifiedReceipt, error) {
	return nil, ErrVerificationUnavailable
}

func isGoogleInvalidReceipt(err error) bool {
	var googleErr *googleapi.Error
	if !errors.As(err, &googleErr) {
		return false
	}
	return googleErr.Code == 400 || googleErr.Code == 401 || googleErr.Code == 403 || googleErr.Code == 404
}

func millisToTime(v int64) time.Time {
	if v <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(v).UTC()
}
