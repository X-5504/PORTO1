// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

type LeaderboardScope string
type LeaderboardPeriod string

const (
	LeaderboardScopeGlobal  LeaderboardScope = "global"
	LeaderboardScopeLocal   LeaderboardScope = "local"
	LeaderboardScopeFriends LeaderboardScope = "friends"

	LeaderboardPeriodAllTime LeaderboardPeriod = "all_time"
	LeaderboardPeriodWeekly  LeaderboardPeriod = "weekly"
	LeaderboardPeriodDaily   LeaderboardPeriod = "daily"
)

type LeaderboardEntry struct {
	ID              string            `json:"id" db:"id"`
	Scope           LeaderboardScope  `json:"scope" db:"scope"`
	ScopeKey        string            `json:"scope_key" db:"scope_key"`
	Period          LeaderboardPeriod `json:"period" db:"period"`
	UserID          string            `json:"user_id" db:"user_id"`
	BestTopSpeedKmh decimal.Decimal   `json:"best_top_speed_kmh" db:"best_top_speed_kmh"`
	TotalDistanceKm decimal.Decimal   `json:"total_distance_km" db:"total_distance_km"`
	Rank            int               `json:"rank" db:"rank"`
	IsVerified      bool              `json:"is_verified" db:"is_verified"`
	ComputedAt      time.Time         `json:"computed_at" db:"computed_at"`
}

func (s LeaderboardScope) Valid() bool {
	return s == LeaderboardScopeGlobal || s == LeaderboardScopeLocal || s == LeaderboardScopeFriends
}

func (p LeaderboardPeriod) Valid() bool {
	return p == LeaderboardPeriodAllTime || p == LeaderboardPeriodWeekly || p == LeaderboardPeriodDaily
}

func ValidateLeaderboardRequest(scope LeaderboardScope, scopeKey string, period LeaderboardPeriod) error {
	if !scope.Valid() {
		return errors.New("scope must be global, local, or friends")
	}
	if !period.Valid() {
		return errors.New("period must be all_time, weekly, or daily")
	}
	if scope == LeaderboardScopeLocal && scopeKey == "" {
		return errors.New("scope_key is required for local leaderboards")
	}
	return nil
}
