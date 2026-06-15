// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type SubscriptionStatus string

const (
	SubscriptionActive   SubscriptionStatus = "active"
	SubscriptionExpired  SubscriptionStatus = "expired"
	SubscriptionCanceled SubscriptionStatus = "canceled"
	SubscriptionPending  SubscriptionStatus = "pending"
	SubscriptionGrace    SubscriptionStatus = "grace"
)

type Subscription struct {
	ID             string             `json:"id" db:"id"`
	UserID         string             `json:"user_id" db:"user_id"`
	Platform       string             `json:"platform" db:"platform"`
	PurchaseToken  string             `json:"-" db:"purchase_token"`
	ProductID      string             `json:"product_id" db:"product_id"`
	Price          decimal.Decimal    `json:"price" db:"price"`
	CurrencyCode   string             `json:"currency_code" db:"currency_code"`
	Status         SubscriptionStatus `json:"status" db:"status"`
	StartedAt      time.Time          `json:"started_at" db:"started_at"`
	ExpiresAt      time.Time          `json:"expires_at" db:"expires_at"`
	LastVerifiedAt time.Time          `json:"last_verified_at" db:"last_verified_at"`
	CreatedAt      time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" db:"updated_at"`
}

type VerifiedReceipt struct {
	PurchaseToken string             `json:"purchase_token" db:"purchase_token"`
	ProductID     string             `json:"product_id" db:"product_id"`
	Price         decimal.Decimal    `json:"price" db:"price"`
	CurrencyCode  string             `json:"currency_code" db:"currency_code"`
	Status        SubscriptionStatus `json:"status" db:"status"`
	StartedAt     time.Time          `json:"started_at" db:"started_at"`
	ExpiresAt     time.Time          `json:"expires_at" db:"expires_at"`
}

func (r VerifiedReceipt) Validate(now time.Time) error {
	if strings.TrimSpace(r.PurchaseToken) == "" {
		return errors.New("purchase_token is required")
	}
	if strings.TrimSpace(r.ProductID) == "" {
		return errors.New("product_id is required")
	}
	if r.CurrencyCode == "" || len(r.CurrencyCode) != 3 {
		return errors.New("currency_code must be a three-letter code")
	}
	if r.Price.LessThan(decimal.Zero) {
		return errors.New("price must not be negative")
	}
	if r.StartedAt.IsZero() {
		return errors.New("started_at is required")
	}
	if !r.ExpiresAt.After(now) {
		return errors.New("expires_at must be after the current time")
	}
	if r.Status != SubscriptionActive && r.Status != SubscriptionGrace {
		return errors.New("receipt status is not active")
	}
	return nil
}
