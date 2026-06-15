// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package service

import "errors"

var (
	ErrValidation              = errors.New("validation failed")
	ErrUserNotFound            = errors.New("user not found")
	ErrVehicleNotFound         = errors.New("vehicle not found")
	ErrVehicleLimitExceeded    = errors.New("vehicle limit exceeded")
	ErrDailyQuotaExceeded      = errors.New("daily trip quota exceeded")
	ErrPremiumRequired         = errors.New("premium subscription required")
	ErrInvalidReceipt          = errors.New("invalid receipt")
	ErrExpiredReceipt          = errors.New("expired receipt")
	ErrDuplicateReceipt        = errors.New("duplicate receipt")
	ErrVerificationUnavailable = errors.New("receipt verification unavailable")
	ErrNavigationUnavailable   = errors.New("navigation provider unavailable")
	ErrNoRoute                 = errors.New("no route found")
	ErrNoPlace                 = errors.New("no matching place found")
	ErrPlaceSearchUnsupported  = errors.New("place search unsupported by selected provider")
)
