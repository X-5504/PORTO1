-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE leaderboards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    scope TEXT NOT NULL CHECK (scope IN ('global', 'local', 'friends')),
    scope_key TEXT NOT NULL DEFAULT '',
    period TEXT NOT NULL CHECK (period IN ('all_time', 'weekly', 'daily')),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    best_top_speed_kmh NUMERIC(6,2) NOT NULL CHECK (best_top_speed_kmh >= 0.00 AND best_top_speed_kmh <= 9999.99),
    total_distance_km NUMERIC(10,3) NOT NULL DEFAULT 0.000 CHECK (total_distance_km >= 0.000 AND total_distance_km <= 9999999.999),
    rank INTEGER NOT NULL CHECK (rank > 0),
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    computed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (scope, scope_key, period, user_id)
);

CREATE INDEX idx_leaderboards_lookup ON leaderboards (scope, scope_key, period, rank);
