// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const MaxVehiclesPerUser = 50

type Vehicle struct {
	ID          string          `json:"id" db:"id"`
	UserID      string          `json:"user_id" db:"user_id"`
	Make        string          `json:"make" db:"make"`
	Model       string          `json:"model" db:"model"`
	Year        int             `json:"year" db:"year"`
	Nickname    *string         `json:"nickname,omitempty" db:"nickname"`
	TopSpeedKmh decimal.Decimal `json:"top_speed_kmh" db:"top_speed_kmh"`
	IsPrimary   bool            `json:"is_primary" db:"is_primary"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

func (v Vehicle) Validate(now time.Time) error {
	if strings.TrimSpace(v.UserID) == "" {
		return errors.New("user_id is required")
	}
	if l := len(strings.TrimSpace(v.Make)); l < 1 || l > 50 {
		return errors.New("make must be 1 to 50 characters")
	}
	if l := len(strings.TrimSpace(v.Model)); l < 1 || l > 50 {
		return errors.New("model must be 1 to 50 characters")
	}
	currentYear := now.UTC().Year()
	if v.Year < 1900 || v.Year > currentYear {
		return errors.New("year must be between 1900 and the current calendar year")
	}
	if v.Nickname != nil && len(*v.Nickname) > 30 {
		return errors.New("nickname must be at most 30 characters")
	}
	return nil
}
