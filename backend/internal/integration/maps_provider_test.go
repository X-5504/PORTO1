// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"overtake/backend/internal/model"

	"github.com/shopspring/decimal"
)

func TestOSRMClientRouteAndUnsupportedPlaceSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"Ok","routes":[{"distance":6980,"duration":455.2,"geometry":"encoded"}]}`))
	}))
	defer server.Close()

	client := NewOSRMClient(server.URL)
	route, err := client.Route(context.Background(), point("-6.173127", "106.829249"), point("-6.208750", "106.845627"))
	if err != nil {
		t.Fatalf("Route unexpected error: %v", err)
	}
	if route.Provider != "osrm" {
		t.Fatalf("provider = %q, want osrm", route.Provider)
	}
	if got := route.DistanceKm.StringFixed(3); got != "6.980" {
		t.Fatalf("distance = %s, want 6.980", got)
	}
	if route.DurationSecs != 455 {
		t.Fatalf("duration = %d, want 455", route.DurationSecs)
	}

	_, err = client.ResolvePlace(context.Background(), "Monas")
	if !errors.Is(err, ErrPlaceSearchUnsupported) {
		t.Fatalf("ResolvePlace error = %v, want ErrPlaceSearchUnsupported", err)
	}
}

func TestGoogleMapsClientRouteAndPlaceResolution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/directions/json" {
			_, _ = w.Write([]byte(`{"status":"OK","routes":[{"overview_polyline":{"points":"encoded"},"legs":[{"distance":{"value":1234},"duration":{"value":88}}]}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"OK","candidates":[{"geometry":{"location":{"lat":-6.175100,"lng":106.827200}}}]}`))
	}))
	defer server.Close()

	client := NewGoogleMapsClient(server.URL, "test-key")
	route, err := client.Route(context.Background(), point("-6.173127", "106.829249"), point("-6.208750", "106.845627"))
	if err != nil {
		t.Fatalf("Route unexpected error: %v", err)
	}
	if route.Provider != "google_maps" || route.DistanceKm.StringFixed(3) != "1.234" || route.DurationSecs != 88 {
		t.Fatalf("unexpected route: %+v", route)
	}

	resolved, err := client.ResolvePlace(context.Background(), "Monas")
	if err != nil {
		t.Fatalf("ResolvePlace unexpected error: %v", err)
	}
	if resolved.Lat.StringFixed(6) != "-6.175100" || resolved.Lng.StringFixed(6) != "106.827200" {
		t.Fatalf("resolved point = %+v", resolved)
	}
}

func TestWazeClientRouteAndPlaceResolution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/route" {
			_, _ = w.Write([]byte(`{"distance_km":"7.125","duration_secs":512,"polyline":"encoded"}`))
			return
		}
		_, _ = w.Write([]byte(`{"lat":"-6.175100","lng":"106.827200"}`))
	}))
	defer server.Close()

	client := NewWazeClient(server.URL, "test-key")
	route, err := client.Route(context.Background(), point("-6.173127", "106.829249"), point("-6.208750", "106.845627"))
	if err != nil {
		t.Fatalf("Route unexpected error: %v", err)
	}
	if route.Provider != "waze" || route.DistanceKm.StringFixed(3) != "7.125" || route.DurationSecs != 512 {
		t.Fatalf("unexpected route: %+v", route)
	}

	resolved, err := client.ResolvePlace(context.Background(), "Monas")
	if err != nil {
		t.Fatalf("ResolvePlace unexpected error: %v", err)
	}
	if resolved.Lat.StringFixed(6) != "-6.175100" || resolved.Lng.StringFixed(6) != "106.827200" {
		t.Fatalf("resolved point = %+v", resolved)
	}
}

func point(lat string, lng string) model.GeoPoint {
	return model.GeoPoint{
		Lat: decimal.RequireFromString(lat),
		Lng: decimal.RequireFromString(lng),
	}
}
