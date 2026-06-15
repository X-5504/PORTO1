// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import (
	"context"
	"encoding/json"
	"net/http"

	"overtake/backend/internal/model"
)

type MapsProvider interface {
	Route(ctx context.Context, from model.GeoPoint, to model.GeoPoint) (*model.Route, error)
	ResolvePlace(ctx context.Context, query string) (*model.GeoPoint, error)
}

func decodeJSON(ctx context.Context, client *http.Client, request *http.Request, target any) error {
	response, err := client.Do(request.WithContext(ctx))
	if err != nil {
		return ErrProviderUnavailable
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return ErrNoPlace
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ErrProviderUnavailable
	}
	decoder := json.NewDecoder(response.Body)
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return ErrProviderUnavailable
	}
	return nil
}
