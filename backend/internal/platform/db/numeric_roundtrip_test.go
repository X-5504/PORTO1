// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package db

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"pgregory.net/rapid"
)

func TestNumericRoundTripProperty(t *testing.T) {
	dsn := os.Getenv("NUMERIC_TEST_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("MIGRATION_TEST_DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("set NUMERIC_TEST_DATABASE_URL or MIGRATION_TEST_DATABASE_URL to run NUMERIC round-trip property test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()

	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `
		CREATE TEMP TABLE exact_numeric_probe (
			distance_km NUMERIC(10,3),
			speed_kmh NUMERIC(6,2),
			lat NUMERIC(9,6),
			price NUMERIC(12,2)
		) ON COMMIT PRESERVE ROWS
	`); err != nil {
		t.Fatalf("create temp table: %v", err)
	}

	rapid.Check(t, func(t *rapid.T) {
		distance := generatedDecimal(t, "distance", 0, 9999999, 3)
		speed := generatedDecimal(t, "speed", 0, 9999, 2)
		lat := generatedDecimal(t, "lat", -90, 90, 6)
		price := generatedDecimal(t, "price", 0, 9999999999, 2)

		var gotDistance, gotSpeed, gotLat, gotPrice string
		err := conn.QueryRow(ctx, `
			INSERT INTO exact_numeric_probe (distance_km, speed_kmh, lat, price)
			VALUES ($1::numeric, $2::numeric, $3::numeric, $4::numeric)
			RETURNING distance_km::text, speed_kmh::text, lat::text, price::text
		`, distance, speed, lat, price).Scan(&gotDistance, &gotSpeed, &gotLat, &gotPrice)
		if err != nil {
			t.Fatalf("round trip insert: %v", err)
		}

		assertDecimalEqual(t, gotDistance, distance)
		assertDecimalEqual(t, gotSpeed, speed)
		assertDecimalEqual(t, gotLat, lat)
		assertDecimalEqual(t, gotPrice, price)
	})
}

func generatedDecimal(t *rapid.T, label string, minWhole int, maxWhole int, scale int32) string {
	whole := rapid.IntRange(minWhole, maxWhole).Draw(t, label+"_whole")
	denominator := decimal.NewFromInt(1)
	for i := int32(0); i < scale; i++ {
		denominator = denominator.Mul(decimal.NewFromInt(10))
	}
	fracMax := denominator.IntPart() - 1
	frac := rapid.Int64Range(0, fracMax).Draw(t, label+"_fraction")
	value := decimal.NewFromInt(int64(whole)).Add(decimal.NewFromInt(frac).Div(denominator))
	return value.StringFixed(scale)
}

func assertDecimalEqual(t *rapid.T, got string, want string) {
	t.Helper()
	gotDecimal, err := decimal.NewFromString(got)
	if err != nil {
		t.Fatalf("parse got decimal %q: %v", got, err)
	}
	wantDecimal, err := decimal.NewFromString(want)
	if err != nil {
		t.Fatalf("parse want decimal %q: %v", want, err)
	}
	if !gotDecimal.Equal(wantDecimal) {
		t.Fatalf("got %s, want %s", gotDecimal, wantDecimal)
	}
}
