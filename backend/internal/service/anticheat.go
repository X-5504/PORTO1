// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import (
	"sort"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
)

type Verdict string

const (
	VerdictAccept Verdict = "ACCEPT"
	VerdictReject Verdict = "REJECT"
)

type AntiCheat struct{}

var (
	maxPlausibleTopSpeedKmh = decimal.RequireFromString("500.00")
	maxSegmentSpeedKmh      = decimal.RequireFromString("600.00")
	maxAccelerationKmhSec   = decimal.RequireFromString("40.00")
	maxAvgDeviationRatio    = decimal.RequireFromString("0.15")
	oneDecimal              = decimal.NewFromInt(1)
	twoDecimal              = decimal.NewFromInt(2)
	secondsPerHourDecimal   = decimal.NewFromInt(3600)
	earthRadiusKmDecimal    = decimal.RequireFromString("6371.0088")
	piDecimal               = decimal.RequireFromString("3.141592653589793238462643383279502884197")
	degreesPerRadianDecimal = decimal.NewFromInt(180)
)

func NewAntiCheat() *AntiCheat {
	return &AntiCheat{}
}

func (a *AntiCheat) Inspect(trip *model.Trip) Verdict {
	if trip == nil {
		return VerdictReject
	}
	duration := trip.EndedAt.Sub(trip.StartedAt)
	if duration <= 0 || trip.DistanceKm.LessThan(decimal.Zero) {
		return VerdictReject
	}
	if len(trip.TelemetrySamples) < 2 {
		return VerdictReject
	}
	if trip.TopSpeedKmh.GreaterThan(maxPlausibleTopSpeedKmh) {
		return VerdictReject
	}
	if trip.TopSpeedKmh.LessThan(trip.AvgSpeedKmh) {
		return VerdictReject
	}

	durationSeconds := decimal.NewFromInt(duration.Milliseconds()).Div(decimal.NewFromInt(1000))
	if durationSeconds.LessThanOrEqual(decimal.Zero) {
		return VerdictReject
	}
	impliedAvg := trip.DistanceKm.Div(durationSeconds.Div(secondsPerHourDecimal))
	denominator := maxDecimal(impliedAvg.Abs(), oneDecimal)
	deviation := trip.AvgSpeedKmh.Sub(impliedAvg).Abs().Div(denominator)
	if deviation.GreaterThan(maxAvgDeviationRatio) {
		return VerdictReject
	}

	samples := append([]model.TelemetrySample(nil), trip.TelemetrySamples...)
	sort.Slice(samples, func(i, j int) bool {
		return samples[i].RecordedAt.Before(samples[j].RecordedAt)
	})
	for i := 1; i < len(samples); i++ {
		prev := samples[i-1]
		next := samples[i]
		delta := next.RecordedAt.Sub(prev.RecordedAt)
		if delta <= 0 {
			return VerdictReject
		}

		deltaSeconds := decimal.NewFromInt(delta.Milliseconds()).Div(decimal.NewFromInt(1000))
		deltaHours := deltaSeconds.Div(secondsPerHourDecimal)
		segmentKm := segmentDistanceKm(prev, next)
		segmentSpeed := segmentKm.Div(deltaHours)
		if segmentSpeed.GreaterThan(maxSegmentSpeedKmh) {
			return VerdictReject
		}

		acceleration := next.SpeedKmh.Sub(prev.SpeedKmh).Abs().Div(deltaSeconds)
		if acceleration.GreaterThan(maxAccelerationKmhSec) {
			return VerdictReject
		}
	}

	return VerdictAccept
}

func maxDecimal(a decimal.Decimal, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThan(b) {
		return a
	}
	return b
}

func segmentDistanceKm(a model.TelemetrySample, b model.TelemetrySample) decimal.Decimal {
	dLat := decimalRadians(b.Lat.Sub(a.Lat).Abs())
	dLng := decimalRadians(b.Lng.Sub(a.Lng).Abs())
	meanLat := decimalRadians(a.Lat.Add(b.Lat).Div(twoDecimal))

	x := dLng.Mul(decimalCos(meanLat))
	y := dLat
	angularDistance := decimalSqrt(x.Mul(x).Add(y.Mul(y)))
	return earthRadiusKmDecimal.Mul(angularDistance).Round(6)
}

func decimalRadians(degrees decimal.Decimal) decimal.Decimal {
	return degrees.Mul(piDecimal).Div(degreesPerRadianDecimal)
}

func decimalCos(radians decimal.Decimal) decimal.Decimal {
	x2 := radians.Mul(radians)
	term := oneDecimal
	result := oneDecimal
	subtract := true
	for n := int64(1); n <= 8; n++ {
		denominator := decimal.NewFromInt((2*n - 1) * (2 * n))
		term = term.Mul(x2).Div(denominator)
		if subtract {
			result = result.Sub(term)
		} else {
			result = result.Add(term)
		}
		subtract = !subtract
	}
	if result.LessThan(decimal.Zero) {
		return decimal.Zero
	}
	return result
}

func decimalSqrt(value decimal.Decimal) decimal.Decimal {
	if value.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero
	}
	estimate := oneDecimal
	if value.GreaterThan(oneDecimal) {
		estimate = value.Div(twoDecimal)
	}
	for i := 0; i < 32; i++ {
		estimate = estimate.Add(value.Div(estimate)).Div(twoDecimal)
	}
	return estimate
}
