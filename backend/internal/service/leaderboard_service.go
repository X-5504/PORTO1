// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"fmt"
	"time"

	"overtake/backend/internal/model"
	"overtake/backend/internal/repository"
)

type LeaderboardService struct {
	repo leaderboardRepository
	now  func() time.Time
}

type leaderboardRepository interface {
	Rebuild(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod, friendIDs []string, at time.Time) error
	List(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod) ([]model.LeaderboardEntry, error)
}

func NewLeaderboardService(repo leaderboardRepository) *LeaderboardService {
	return &LeaderboardService{repo: repo, now: time.Now}
}

var _ leaderboardRepository = (*repository.LeaderboardRepository)(nil)

func (s *LeaderboardService) GetLeaderboard(ctx context.Context, requesterID string, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod, friendIDs []string) ([]model.LeaderboardEntry, error) {
	if period == "" {
		period = model.LeaderboardPeriodAllTime
	}
	if scope == model.LeaderboardScopeGlobal {
		scopeKey = ""
	}
	if scope == model.LeaderboardScopeFriends {
		scopeKey = requesterID
		friendIDs = appendUnique(friendIDs, requesterID)
	}
	if err := model.ValidateLeaderboardRequest(scope, scopeKey, period); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	if err := s.repo.Rebuild(ctx, scope, scopeKey, period, friendIDs, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.List(ctx, scope, scopeKey, period)
}

func appendUnique(values []string, value string) []string {
	if value == "" {
		return values
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
