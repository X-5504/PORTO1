-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vehicle_id UUID REFERENCES vehicles(id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ NOT NULL,
    distance_km NUMERIC(10,3) NOT NULL CHECK (distance_km >= 0.001 AND distance_km <= 9999999.999),
    avg_speed_kmh NUMERIC(6,2) NOT NULL CHECK (avg_speed_kmh >= 0.00 AND avg_speed_kmh <= 9999.99),
    top_speed_kmh NUMERIC(6,2) NOT NULL CHECK (top_speed_kmh >= 0.00 AND top_speed_kmh <= 9999.99),
    fuel_economy_kmpl NUMERIC(6,3) NOT NULL CHECK (fuel_economy_kmpl >= 0.000 AND fuel_economy_kmpl <= 999.999),
    start_lat NUMERIC(9,6) CHECK (start_lat IS NULL OR (start_lat >= -90.000000 AND start_lat <= 90.000000)),
    start_lng NUMERIC(10,6) CHECK (start_lng IS NULL OR (start_lng >= -180.000000 AND start_lng <= 180.000000)),
    end_lat NUMERIC(9,6) CHECK (end_lat IS NULL OR (end_lat >= -90.000000 AND end_lat <= 90.000000)),
    end_lng NUMERIC(10,6) CHECK (end_lng IS NULL OR (end_lng >= -180.000000 AND end_lng <= 180.000000)),
    is_flagged BOOLEAN NOT NULL DEFAULT FALSE,
    trip_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_trips_time_order CHECK (ended_at > started_at)
);

CREATE INDEX idx_trips_user_date ON trips (user_id, trip_date);
CREATE INDEX idx_trips_vehicle_id ON trips (vehicle_id);
CREATE INDEX idx_trips_leaderboard_eligible ON trips (is_flagged, top_speed_kmh DESC, distance_km DESC);
