// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package repository

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

func stringFromNull(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func nullableString(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

func decimalString(v decimal.Decimal) string {
	return v.String()
}

func nullableDecimalString(v *decimal.Decimal) any {
	if v == nil {
		return nil
	}
	return v.String()
}

func parseDecimal(v string) (decimal.Decimal, error) {
	return decimal.NewFromString(v)
}
