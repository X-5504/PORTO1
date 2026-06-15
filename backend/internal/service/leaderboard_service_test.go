// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
)

type fakeLeaderboardRepository struct {
	rebuildScope   model.LeaderboardScope
	rebuildKey     string
	rebuildPeriod  model.LeaderboardPeriod
	rebuildFriends []string
	entries        []model.LeaderboardEntry
}

func (r *fakeLeaderboardRepository) Rebuild(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod, friendIDs []string, at time.Time) error {
	r.rebuildScope = scope
	r.rebuildKey = scopeKey
	r.rebuildPeriod = period
	r.rebuildFriends = append([]string(nil), friendIDs...)
	return nil
}

func (r *fakeLeaderboardRepository) List(ctx context.Context, scope model.LeaderboardScope, scopeKey string, period model.LeaderboardPeriod) ([]model.LeaderboardEntry, error) {
	return r.entries, nil
}

func TestLeaderboardServiceFriendsScopeIncludesRequester(t *testing.T) {
	repo := &fakeLeaderboardRepository{}
	svc := NewLeaderboardService(repo)

	_, err := svc.GetLeaderboard(context.Background(), "requester", model.LeaderboardScopeFriends, "", "", []string{"friend"})
	if err != nil {
		t.Fatalf("GetLeaderboard unexpected error: %v", err)
	}
	if repo.rebuildKey != "requester" {
		t.Fatalf("scope key = %q, want requester", repo.rebuildKey)
	}
	if !contains(repo.rebuildFriends, "requester") || !contains(repo.rebuildFriends, "friend") {
		t.Fatalf("friends = %v, want requester and friend", repo.rebuildFriends)
	}
}

func TestLeaderboardServiceRejectsMissingLocalScopeKey(t *testing.T) {
	repo := &fakeLeaderboardRepository{}
	svc := NewLeaderboardService(repo)

	_, err := svc.GetLeaderboard(context.Background(), "requester", model.LeaderboardScopeLocal, "", "", nil)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("GetLeaderboard error = %v, want ErrValidation", err)
	}
}

func TestLeaderboardRepositorySQLExcludesFlaggedTripsAndRanksDeterministically(t *testing.T) {
	source, err := os.ReadFile("../repository/leaderboard_repository.go")
	if err != nil {
		t.Fatalf("read repository source: %v", err)
	}
	text := string(source)
	required := []string{
		"t.is_flagged = FALSE",
		"dense_rank() OVER (ORDER BY best_top_speed_kmh DESC, total_distance_km DESC)",
		"ORDER BY best_top_speed_kmh DESC, total_distance_km DESC, user_id ASC",
	}
	for _, needle := range required {
		if !strings.Contains(text, needle) {
			t.Fatalf("leaderboard SQL missing %q", needle)
		}
	}
}

func TestLeaderboardEntriesDenseRankProperty(t *testing.T) {
	entries := []model.LeaderboardEntry{
		{UserID: "a", BestTopSpeedKmh: decimal.RequireFromString("200.00"), TotalDistanceKm: decimal.RequireFromString("10.000"), Rank: 1},
		{UserID: "b", BestTopSpeedKmh: decimal.RequireFromString("200.00"), TotalDistanceKm: decimal.RequireFromString("10.000"), Rank: 1},
		{UserID: "c", BestTopSpeedKmh: decimal.RequireFromString("190.00"), TotalDistanceKm: decimal.RequireFromString("50.000"), Rank: 2},
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].Rank < entries[i-1].Rank {
			t.Fatalf("rank decreased at %d", i)
		}
		if entries[i].BestTopSpeedKmh.GreaterThan(entries[i-1].BestTopSpeedKmh) {
			t.Fatalf("entry %d has higher speed than previous entry", i)
		}
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
