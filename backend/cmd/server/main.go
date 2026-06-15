// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"overtake/backend/internal/handler"
	"overtake/backend/internal/integration"
	"overtake/backend/internal/platform/db"
	"overtake/backend/internal/platform/logging"
	"overtake/backend/internal/platform/middleware"
	"overtake/backend/internal/repository"
	"overtake/backend/internal/service"
	cruisews "overtake/backend/internal/ws"

	"github.com/go-chi/chi/v5"
)

type config struct {
	HTTPAddr              string
	DatabaseURL           string
	LogLevel              string
	AuthHMACSecret        string
	GooglePlayPackageName string
	GoogleCredentialsFile string
	MapProvider           string
	OSRMBaseURL           string
	GoogleMapsAPIKey      string
	GoogleMapsBaseURL     string
	WazeBaseURL           string
	WazeAPIKey            string
}

func main() {
	cfg, cfgErr := loadConfig()
	log := logging.New(cfg.LogLevel)
	if cfgErr != nil {
		log.Error("configuration failed", slog.String("error", cfgErr.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL, log)
	if err != nil {
		log.Error("database initialization failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	tripRepo := repository.NewTripRepository(pool)
	vehicleRepo := repository.NewVehicleRepository(pool)
	subscriptionRepo := repository.NewSubscriptionRepository(pool)
	eventRepo := repository.NewEventRepository(pool)
	leaderboardRepo := repository.NewLeaderboardRepository(pool)

	receiptVerifier := buildReceiptVerifier(ctx, cfg, log)
	subscriptionService := service.NewSubscriptionService(subscriptionRepo, receiptVerifier, cfg.GooglePlayPackageName)
	tripService := service.NewTripService(tripRepo, service.NewAntiCheat())
	garageService := service.NewGarageService(vehicleRepo)
	leaderboardService := service.NewLeaderboardService(leaderboardRepo)
	eventService := service.NewEventService(eventRepo, subscriptionService)
	navigationService := service.NewNavigationService(buildMapsProvider(cfg, log))

	hub := cruisews.NewHub(log)
	go hub.Run(ctx)

	router := chi.NewRouter()
	router.Use(middleware.Recover(log))
	router.Use(middleware.RequestLog(log))
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	router.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.AuthHMACSecret, log))
		handler.NewTripHandler(tripService, log).RegisterRoutes(r)
		handler.NewGarageHandler(garageService, log).RegisterRoutes(r)
		handler.NewLeaderboardHandler(leaderboardService, log).RegisterRoutes(r)
		handler.NewSubscriptionHandler(subscriptionService, log).RegisterRoutes(r)
		handler.NewEventHandler(eventService, log).RegisterRoutes(r)
		handler.NewNavigationHandler(navigationService, log).RegisterRoutes(r)
		handler.NewCruiseHandler(hub, subscriptionService, log).RegisterRoutes(r)
		handler.NewProfileHandler(userRepo, log).RegisterRoutes(r)
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("server listening", slog.String("addr", cfg.HTTPAddr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			log.Error("server failed", slog.String("error", err.Error()))
		}
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("server shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("server stopped")
}

func loadConfig() (config, error) {
	if err := loadDotEnv(".env", "../.env"); err != nil {
		return config{}, err
	}

	cfg := config{
		HTTPAddr:              env("HTTP_ADDR", ":8080"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		LogLevel:              env("LOG_LEVEL", "info"),
		AuthHMACSecret:        os.Getenv("OVERTAKE_AUTH_HMAC_SECRET"),
		GooglePlayPackageName: os.Getenv("GOOGLE_PLAY_PACKAGE_NAME"),
		GoogleCredentialsFile: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		MapProvider:           strings.ToLower(env("MAP_PROVIDER", "osrm")),
		OSRMBaseURL:           os.Getenv("OSRM_BASE_URL"),
		GoogleMapsAPIKey:      os.Getenv("GOOGLE_MAPS_API_KEY"),
		GoogleMapsBaseURL:     os.Getenv("GOOGLE_MAPS_BASE_URL"),
		WazeBaseURL:           os.Getenv("WAZE_BASE_URL"),
		WazeAPIKey:            os.Getenv("WAZE_API_KEY"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.AuthHMACSecret == "" {
		return cfg, errors.New("OVERTAKE_AUTH_HMAC_SECRET is required")
	}
	switch cfg.MapProvider {
	case "osrm":
		if cfg.OSRMBaseURL == "" {
			return cfg, errors.New("OSRM_BASE_URL is required when MAP_PROVIDER=osrm")
		}
	case "google_maps":
		if cfg.GoogleMapsAPIKey == "" || cfg.GoogleMapsBaseURL == "" {
			return cfg, errors.New("GOOGLE_MAPS_API_KEY and GOOGLE_MAPS_BASE_URL are required when MAP_PROVIDER=google_maps")
		}
	case "waze":
		if cfg.WazeBaseURL == "" {
			return cfg, errors.New("WAZE_BASE_URL is required when MAP_PROVIDER=waze")
		}
	default:
		return cfg, fmt.Errorf("MAP_PROVIDER must be one of osrm, google_maps, or waze")
	}
	return cfg, nil
}

func buildReceiptVerifier(ctx context.Context, cfg config, log *slog.Logger) integration.ReceiptVerifier {
	if cfg.GooglePlayPackageName == "" {
		log.Warn("google play package not configured; subscription verification will return 503")
		return integration.UnavailableReceiptVerifier{Reason: "GOOGLE_PLAY_PACKAGE_NAME is not configured"}
	}
	client, err := integration.NewPlayBillingClient(ctx, cfg.GoogleCredentialsFile, log)
	if err != nil {
		log.Warn("google play client unavailable; subscription verification will return 503", slog.String("error", err.Error()))
		return integration.UnavailableReceiptVerifier{Reason: err.Error()}
	}
	return client
}

func buildMapsProvider(cfg config, log *slog.Logger) integration.MapsProvider {
	switch cfg.MapProvider {
	case "google_maps":
		log.Info("navigation provider selected", slog.String("provider", "google_maps"))
		return integration.NewGoogleMapsClient(cfg.GoogleMapsBaseURL, cfg.GoogleMapsAPIKey)
	case "waze":
		log.Info("navigation provider selected", slog.String("provider", "waze"))
		return integration.NewWazeClient(cfg.WazeBaseURL, cfg.WazeAPIKey)
	default:
		log.Info("navigation provider selected", slog.String("provider", "osrm"))
		return integration.NewOSRMClient(cfg.OSRMBaseURL)
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func loadDotEnv(paths ...string) error {
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return fmt.Errorf("load %s: %w", path, err)
		}
		if err := parseDotEnv(file); err != nil {
			_ = file.Close()
			return fmt.Errorf("load %s: %w", path, err)
		}
		if err := file.Close(); err != nil {
			return fmt.Errorf("close %s: %w", path, err)
		}
	}
	return nil
}

func parseDotEnv(reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("line %d must be KEY=VALUE", lineNumber)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("line %d has empty key", lineNumber)
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("line %d: %w", lineNumber, err)
			}
		}
	}
	return scanner.Err()
}
