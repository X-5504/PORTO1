-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    make TEXT NOT NULL CHECK (length(make) BETWEEN 1 AND 50),
    model TEXT NOT NULL CHECK (length(model) BETWEEN 1 AND 50),
    year SMALLINT NOT NULL CHECK (year BETWEEN 1900 AND 9999),
    nickname TEXT CHECK (nickname IS NULL OR length(nickname) <= 30),
    top_speed_kmh NUMERIC(6,2) NOT NULL DEFAULT 0.00 CHECK (top_speed_kmh >= 0.00 AND top_speed_kmh <= 500.00),
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_vehicles_user_id ON vehicles (user_id);
CREATE UNIQUE INDEX idx_vehicles_one_primary_per_user ON vehicles (user_id) WHERE is_primary;
