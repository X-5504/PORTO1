// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"testing"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
	"pgregory.net/rapid"
)

func TestAntiCheatInspectHeuristics(t *testing.T) {
	engine := NewAntiCheat()

	tests := []struct {
		name   string
		mutate func(*model.Trip)
		want   Verdict
	}{
		{
			name: "accepts plausible telemetry",
			want: VerdictAccept,
		},
		{
			name: "rejects top speed above road ceiling",
			mutate: func(trip *model.Trip) {
				trip.TopSpeedKmh = decimal.RequireFromString("501.00")
			},
			want: VerdictReject,
		},
		{
			name: "rejects top speed below average",
			mutate: func(trip *model.Trip) {
				trip.TopSpeedKmh = decimal.RequireFromString("59.99")
			},
			want: VerdictReject,
		},
		{
			name: "rejects average speed deviation",
			mutate: func(trip *model.Trip) {
				trip.AvgSpeedKmh = decimal.RequireFromString("90.00")
				trip.TopSpeedKmh = decimal.RequireFromString("100.00")
			},
			want: VerdictReject,
		},
		{
			name: "rejects gps teleport",
			mutate: func(trip *model.Trip) {
				trip.TelemetrySamples[1].Lat = decimal.RequireFromString("10.000000")
			},
			want: VerdictReject,
		},
		{
			name: "rejects impossible acceleration",
			mutate: func(trip *model.Trip) {
				trip.TopSpeedKmh = decimal.RequireFromString("500.00")
				trip.TelemetrySamples[1].Lat = trip.TelemetrySamples[0].Lat
				trip.TelemetrySamples[1].Lng = trip.TelemetrySamples[0].Lng
				trip.TelemetrySamples[1].RecordedAt = trip.TelemetrySamples[0].RecordedAt.Add(time.Second)
				trip.TelemetrySamples[1].SpeedKmh = decimal.RequireFromString("100.00")
			},
			want: VerdictReject,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trip := plausibleTrip()
			if tt.mutate != nil {
				tt.mutate(trip)
			}
			if got := engine.Inspect(trip); got != tt.want {
				t.Fatalf("Inspect() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestAntiCheatRejectsAnyTopSpeedAboveCeiling(t *testing.T) {
	engine := NewAntiCheat()
	rapid.Check(t, func(t *rapid.T) {
		topSpeed := rapid.IntRange(501, 9999).Draw(t, "top_speed_kmh")
		trip := plausibleTrip()
		trip.TopSpeedKmh = decimal.NewFromInt(int64(topSpeed))
		if got := engine.Inspect(trip); got != VerdictReject {
			t.Fatalf("Inspect() = %s for top_speed_kmh=%d, want REJECT", got, topSpeed)
		}
	})
}

func plausibleTrip() *model.Trip {
	startedAt := time.Date(2026, 6, 10, 8, 0, 0, 0, time.UTC)
	endedAt := startedAt.Add(10 * time.Minute)
	return &model.Trip{
		UserID:          "00000000-0000-0000-0000-000000000001",
		StartedAt:       startedAt,
		EndedAt:         endedAt,
		DistanceKm:      decimal.RequireFromString("10.000"),
		AvgSpeedKmh:     decimal.RequireFromString("60.00"),
		TopSpeedKmh:     decimal.RequireFromString("80.00"),
		FuelEconomyKmpl: decimal.RequireFromString("12.000"),
		TelemetrySamples: []model.TelemetrySample{
			{
				Lat:        decimal.RequireFromString("0.000000"),
				Lng:        decimal.RequireFromString("0.000000"),
				SpeedKmh:   decimal.RequireFromString("20.00"),
				RecordedAt: startedAt,
			},
			{
				Lat:        decimal.RequireFromString("0.090000"),
				Lng:        decimal.RequireFromString("0.000000"),
				SpeedKmh:   decimal.RequireFromString("60.00"),
				RecordedAt: endedAt,
			},
		},
	}
}
