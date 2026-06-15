// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package model

import (
	"errors"
	"strings"

	"github.com/shopspring/decimal"
)

type GeoPoint struct {
	Lat decimal.Decimal `json:"lat" db:"lat"`
	Lng decimal.Decimal `json:"lng" db:"lng"`
}

type Route struct {
	Provider     string          `json:"provider"`
	DistanceKm   decimal.Decimal `json:"distance_km"`
	DurationSecs int64           `json:"duration_secs"`
	Polyline     string          `json:"polyline"`
	Origin       GeoPoint        `json:"origin"`
	Destination  GeoPoint        `json:"destination"`
}

func (p GeoPoint) Validate() error {
	if !between(p.Lat, minLatitude, maxLatitude) {
		return errors.New("lat must be between -90 and 90")
	}
	if !between(p.Lng, minLongitude, maxLongitude) {
		return errors.New("lng must be between -180 and 180")
	}
	return nil
}

func ValidatePlaceQuery(query string) error {
	l := len(strings.TrimSpace(query))
	if l < 1 || l > 256 {
		return errors.New("query must be 1 to 256 characters")
	}
	return nil
}
