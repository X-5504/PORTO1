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

type GoogleMapsClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewGoogleMapsClient(baseURL string, apiKey string) *GoogleMapsClient {
	return &GoogleMapsClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *GoogleMapsClient) Route(ctx context.Context, from model.GeoPoint, to model.GeoPoint) (*model.Route, error) {
	if c.apiKey == "" {
		return nil, ErrProviderUnavailable
	}
	if err := from.Validate(); err != nil {
		return nil, err
	}
	if err := to.Validate(); err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("origin", pointParam(from))
	values.Set("destination", pointParam(to))
	values.Set("key", c.apiKey)
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/directions/json?"+values.Encode(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	var payload googleDirectionsResponse
	if err := decodeJSON(ctx, c.client, request, &payload); err != nil {
		return nil, err
	}
	if payload.Status == "ZERO_RESULTS" {
		return nil, ErrNoRoute
	}
	if payload.Status != "OK" || len(payload.Routes) == 0 {
		return nil, ErrProviderUnavailable
	}

	var meters int64
	var seconds int64
	for _, leg := range payload.Routes[0].Legs {
		meters += leg.Distance.Value
		seconds += leg.Duration.Value
	}
	return &model.Route{
		Provider:     "google_maps",
		DistanceKm:   decimal.NewFromInt(meters).Div(decimal.NewFromInt(1000)).Round(3),
		DurationSecs: seconds,
		Polyline:     payload.Routes[0].OverviewPolyline.Points,
		Origin:       from,
		Destination:  to,
	}, nil
}

func (c *GoogleMapsClient) ResolvePlace(ctx context.Context, query string) (*model.GeoPoint, error) {
	if c.apiKey == "" {
		return nil, ErrProviderUnavailable
	}
	if err := model.ValidatePlaceQuery(query); err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("input", strings.TrimSpace(query))
	values.Set("inputtype", "textquery")
	values.Set("fields", "geometry")
	values.Set("key", c.apiKey)
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/place/findplacefromtext/json?"+values.Encode(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}

	var payload googlePlaceResponse
	if err := decodeJSON(ctx, c.client, request, &payload); err != nil {
		return nil, err
	}
	if payload.Status == "ZERO_RESULTS" || len(payload.Candidates) == 0 {
		return nil, ErrNoPlace
	}
	if payload.Status != "OK" {
		return nil, ErrProviderUnavailable
	}

	lat, err := decimal.NewFromString(payload.Candidates[0].Geometry.Location.Lat.String())
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	lng, err := decimal.NewFromString(payload.Candidates[0].Geometry.Location.Lng.String())
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	lat = lat.Round(6)
	lng = lng.Round(6)
	return &model.GeoPoint{Lat: lat, Lng: lng}, nil
}

func pointParam(point model.GeoPoint) string {
	return point.Lat.String() + "," + point.Lng.String()
}

type googleDirectionsResponse struct {
	Status string `json:"status"`
	Routes []struct {
		OverviewPolyline struct {
			Points string `json:"points"`
		} `json:"overview_polyline"`
		Legs []struct {
			Distance struct {
				Value int64 `json:"value"`
			} `json:"distance"`
			Duration struct {
				Value int64 `json:"value"`
			} `json:"duration"`
		} `json:"legs"`
	} `json:"routes"`
}

type googlePlaceResponse struct {
	Status     string `json:"status"`
	Candidates []struct {
		Geometry struct {
			Location struct {
				Lat json.Number `json:"lat"`
				Lng json.Number `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"candidates"`
}
