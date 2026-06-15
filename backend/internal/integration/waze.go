// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
)

type WazeClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewWazeClient(baseURL string, apiKey string) *WazeClient {
	return &WazeClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *WazeClient) Route(ctx context.Context, from model.GeoPoint, to model.GeoPoint) (*model.Route, error) {
	if c.baseURL == "" {
		return nil, ErrProviderUnavailable
	}
	if err := from.Validate(); err != nil {
		return nil, err
	}
	if err := to.Validate(); err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("from_lat", from.Lat.String())
	values.Set("from_lng", from.Lng.String())
	values.Set("to_lat", to.Lat.String())
	values.Set("to_lng", to.Lng.String())
	if c.apiKey != "" {
		values.Set("key", c.apiKey)
	}
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/route?"+values.Encode(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	var payload wazeRouteResponse
	if err := decodeJSON(ctx, c.client, request, &payload); err != nil {
		return nil, err
	}
	distance, err := decimal.NewFromString(payload.DistanceKm)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	return &model.Route{
		Provider:     "waze",
		DistanceKm:   distance.Round(3),
		DurationSecs: payload.DurationSecs,
		Polyline:     payload.Polyline,
		Origin:       from,
		Destination:  to,
	}, nil
}

func (c *WazeClient) ResolvePlace(ctx context.Context, query string) (*model.GeoPoint, error) {
	if c.baseURL == "" {
		return nil, ErrProviderUnavailable
	}
	if err := model.ValidatePlaceQuery(query); err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("query", strings.TrimSpace(query))
	if c.apiKey != "" {
		values.Set("key", c.apiKey)
	}
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/place?"+values.Encode(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	var payload wazePlaceResponse
	if err := decodeJSON(ctx, c.client, request, &payload); err != nil {
		return nil, err
	}
	lat, err := decimal.NewFromString(payload.Lat)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	lng, err := decimal.NewFromString(payload.Lng)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	point := model.GeoPoint{Lat: lat, Lng: lng}
	if err := point.Validate(); err != nil {
		return nil, err
	}
	return &point, nil
}

type wazeRouteResponse struct {
	DistanceKm   string `json:"distance_km"`
	DurationSecs int64  `json:"duration_secs"`
	Polyline     string `json:"polyline"`
}

type wazePlaceResponse struct {
	Lat string `json:"lat"`
	Lng string `json:"lng"`
}
