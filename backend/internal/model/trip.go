// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

const FreeTierDailyTripLimit = 5

var (
	decimalZero         = decimal.Zero
	minDistanceKm       = decimal.RequireFromString("0.001")
	maxDistanceKm       = decimal.RequireFromString("9999999.999")
	minSpeedKmh         = decimal.RequireFromString("0.00")
	maxSpeedKmh         = decimal.RequireFromString("9999.99")
	maxVehicleRecordKmh = decimal.RequireFromString("500.00")
	minFuelEconomyKmpl  = decimal.RequireFromString("0.000")
	maxFuelEconomyKmpl  = decimal.RequireFromString("999.999")
	minLatitude         = decimal.RequireFromString("-90.000000")
	maxLatitude         = decimal.RequireFromString("90.000000")
	minLongitude        = decimal.RequireFromString("-180.000000")
	maxLongitude        = decimal.RequireFromString("180.000000")
	minHeadingDegrees   = decimal.RequireFromString("0.00")
	maxHeadingDegrees   = decimal.RequireFromString("359.99")
)

type Trip struct {
	ID               string            `json:"id" db:"id"`
	UserID           string            `json:"user_id" db:"user_id"`
	VehicleID        *string           `json:"vehicle_id,omitempty" db:"vehicle_id"`
	StartedAt        time.Time         `json:"started_at" db:"started_at"`
	EndedAt          time.Time         `json:"ended_at" db:"ended_at"`
	DistanceKm       decimal.Decimal   `json:"distance_km" db:"distance_km"`
	AvgSpeedKmh      decimal.Decimal   `json:"avg_speed_kmh" db:"avg_speed_kmh"`
	TopSpeedKmh      decimal.Decimal   `json:"top_speed_kmh" db:"top_speed_kmh"`
	FuelEconomyKmpl  decimal.Decimal   `json:"fuel_economy_kmpl" db:"fuel_economy_kmpl"`
	StartLat         *decimal.Decimal  `json:"start_lat,omitempty" db:"start_lat"`
	StartLng         *decimal.Decimal  `json:"start_lng,omitempty" db:"start_lng"`
	EndLat           *decimal.Decimal  `json:"end_lat,omitempty" db:"end_lat"`
	EndLng           *decimal.Decimal  `json:"end_lng,omitempty" db:"end_lng"`
	IsFlagged        bool              `json:"is_flagged" db:"is_flagged"`
	TripDate         time.Time         `json:"trip_date" db:"trip_date"`
	TelemetrySamples []TelemetrySample `json:"telemetry_samples,omitempty" db:"-"`
	CreatedAt        time.Time         `json:"created_at" db:"created_at"`
}

type TelemetrySample struct {
	Lat        decimal.Decimal  `json:"lat" db:"lat"`
	Lng        decimal.Decimal  `json:"lng" db:"lng"`
	SpeedKmh   decimal.Decimal  `json:"speed_kmh" db:"speed_kmh"`
	Heading    *decimal.Decimal `json:"heading_deg,omitempty" db:"heading_deg"`
	Elevation  *decimal.Decimal `json:"elevation_m,omitempty" db:"elevation_m"`
	RecordedAt time.Time        `json:"recorded_at" db:"recorded_at"`
}

func (t *Trip) Validate() error {
	if t == nil {
		return errors.New("trip is required")
	}
	if t.UserID == "" {
		return errors.New("user_id is required")
	}
	if t.StartedAt.IsZero() {
		return errors.New("started_at is required")
	}
	if t.EndedAt.IsZero() {
		return errors.New("ended_at is required")
	}
	if !t.EndedAt.After(t.StartedAt) {
		return errors.New("ended_at must be after started_at")
	}
	if !between(t.DistanceKm, minDistanceKm, maxDistanceKm) {
		return errors.New("distance_km must be between 0.001 and 9999999.999")
	}
	if !between(t.AvgSpeedKmh, minSpeedKmh, maxSpeedKmh) {
		return errors.New("avg_speed_kmh must be between 0.00 and 9999.99")
	}
	if !between(t.TopSpeedKmh, minSpeedKmh, maxSpeedKmh) {
		return errors.New("top_speed_kmh must be between 0.00 and 9999.99")
	}
	if !between(t.FuelEconomyKmpl, minFuelEconomyKmpl, maxFuelEconomyKmpl) {
		return errors.New("fuel_economy_kmpl must be between 0.000 and 999.999")
	}
	if err := validatePoint(t.StartLat, t.StartLng, "start"); err != nil {
		return err
	}
	if err := validatePoint(t.EndLat, t.EndLng, "end"); err != nil {
		return err
	}
	for i, sample := range t.TelemetrySamples {
		if err := sample.Validate(); err != nil {
			return errors.New("telemetry_samples[" + decimal.NewFromInt(int64(i)).String() + "]: " + err.Error())
		}
	}
	t.TripDate = DeriveTripDate(t.StartedAt)
	return nil
}

func (s TelemetrySample) Validate() error {
	if !between(s.Lat, minLatitude, maxLatitude) {
		return errors.New("lat must be between -90 and 90")
	}
	if !between(s.Lng, minLongitude, maxLongitude) {
		return errors.New("lng must be between -180 and 180")
	}
	if s.SpeedKmh.LessThan(decimalZero) {
		return errors.New("speed_kmh must not be negative")
	}
	if s.Heading != nil && !between(*s.Heading, minHeadingDegrees, maxHeadingDegrees) {
		return errors.New("heading_deg must be between 0.00 and 359.99")
	}
	if s.RecordedAt.IsZero() {
		return errors.New("recorded_at is required")
	}
	return nil
}

func DeriveTripDate(startedAt time.Time) time.Time {
	utc := startedAt.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func MaxVehicleRecordKmh() decimal.Decimal {
	return maxVehicleRecordKmh
}

func between(v, min, max decimal.Decimal) bool {
	return !v.LessThan(min) && !v.GreaterThan(max)
}

func validatePoint(lat *decimal.Decimal, lng *decimal.Decimal, label string) error {
	if lat == nil && lng == nil {
		return nil
	}
	if lat == nil || lng == nil {
		return errors.New(label + " coordinates require both latitude and longitude")
	}
	if !between(*lat, minLatitude, maxLatitude) {
		return errors.New(label + "_lat must be between -90 and 90")
	}
	if !between(*lng, minLongitude, maxLongitude) {
		return errors.New(label + "_lng must be between -180 and 180")
	}
	return nil
}
