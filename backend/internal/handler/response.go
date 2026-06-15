// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"overtake/backend/internal/service"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeServiceError(w http.ResponseWriter, err error) {
	status, code, message := mapServiceError(err)
	writeJSON(w, status, map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}

func mapServiceError(err error) (int, string, string) {
	switch {
	case errors.Is(err, service.ErrValidation):
		return http.StatusUnprocessableEntity, "validation_failed", err.Error()
	case errors.Is(err, service.ErrDailyQuotaExceeded):
		return http.StatusTooManyRequests, "daily_quota_exceeded", "daily trip quota has been exceeded"
	case errors.Is(err, service.ErrPremiumRequired):
		return http.StatusPaymentRequired, "premium_required", "premium subscription required"
	case errors.Is(err, service.ErrInvalidReceipt):
		return http.StatusPaymentRequired, "invalid_receipt", "receipt could not be verified"
	case errors.Is(err, service.ErrExpiredReceipt):
		return http.StatusPaymentRequired, "expired_receipt", "receipt is expired"
	case errors.Is(err, service.ErrDuplicateReceipt):
		return http.StatusConflict, "duplicate_receipt", "purchase token has already been used"
	case errors.Is(err, service.ErrVerificationUnavailable):
		return http.StatusServiceUnavailable, "verification_unavailable", "receipt verification is unavailable"
	case errors.Is(err, service.ErrNavigationUnavailable):
		return http.StatusServiceUnavailable, "navigation_unavailable", "navigation provider is unavailable"
	case errors.Is(err, service.ErrPlaceSearchUnsupported):
		return http.StatusNotImplemented, "place_search_unsupported", "place search is unsupported by the selected provider"
	case errors.Is(err, service.ErrNoRoute):
		return http.StatusNotFound, "no_route", "no route found"
	case errors.Is(err, service.ErrNoPlace):
		return http.StatusNotFound, "no_place", "no matching place found"
	case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrVehicleNotFound):
		return http.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, service.ErrVehicleLimitExceeded):
		return http.StatusUnprocessableEntity, "vehicle_limit_exceeded", "garage vehicle limit has been reached"
	default:
		return http.StatusInternalServerError, "internal_error", "internal server error"
	}
}
