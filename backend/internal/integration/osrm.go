// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
)

type OSRMClient struct {
	baseURL string
	client  *http.Client
}

func NewOSRMClient(baseURL string) *OSRMClient {
	return &OSRMClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *OSRMClient) Route(ctx context.Context, from model.GeoPoint, to model.GeoPoint) (*model.Route, error) {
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
	values.Set("overview", "full")
	values.Set("geometries", "polyline")
	coordinates := from.Lng.String() + "," + from.Lat.String() + ";" + to.Lng.String() + "," + to.Lat.String()
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/route/v1/driving/"+coordinates+"?"+values.Encode(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	var payload osrmRouteResponse
	if err := decodeJSON(ctx, c.client, request, &payload); err != nil {
		return nil, err
	}
	if payload.Code == "NoRoute" || len(payload.Routes) == 0 {
		return nil, ErrNoRoute
	}
	if payload.Code != "Ok" {
		return nil, ErrProviderUnavailable
	}

	distanceMeters, err := decimal.NewFromString(payload.Routes[0].Distance.String())
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	durationSeconds, err := decimal.NewFromString(payload.Routes[0].Duration.String())
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	return &model.Route{
		Provider:     "osrm",
		DistanceKm:   distanceMeters.Div(decimal.NewFromInt(1000)).Round(3),
		DurationSecs: durationSeconds.Round(0).IntPart(),
		Polyline:     payload.Routes[0].Geometry,
		Origin:       from,
		Destination:  to,
	}, nil
}

func (c *OSRMClient) ResolvePlace(ctx context.Context, query string) (*model.GeoPoint, error) {
	if err := model.ValidatePlaceQuery(query); err != nil {
		return nil, err
	}
	return nil, ErrPlaceSearchUnsupported
}

type osrmRouteResponse struct {
	Code   string `json:"code"`
	Routes []struct {
		Distance json.Number `json:"distance"`
		Duration json.Number `json:"duration"`
		Geometry string      `json:"geometry"`
	} `json:"routes"`
}
