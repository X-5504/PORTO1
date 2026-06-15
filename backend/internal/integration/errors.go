// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package integration

import "errors"

var (
	ErrInvalidReceipt          = errors.New("invalid receipt")
	ErrVerificationUnavailable = errors.New("verification unavailable")
	ErrProviderUnavailable     = errors.New("provider unavailable")
	ErrNoRoute                 = errors.New("no route found")
	ErrNoPlace                 = errors.New("no matching place found")
	ErrPlaceSearchUnsupported  = errors.New("place search unsupported by provider")
)
