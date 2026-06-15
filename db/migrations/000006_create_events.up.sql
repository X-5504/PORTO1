-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL CHECK (event_type IN ('carmeet', 'street_race')),
    title TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 120),
    description TEXT CHECK (description IS NULL OR length(description) <= 2000),
    venue_lat NUMERIC(9,6) NOT NULL CHECK (venue_lat >= -90.000000 AND venue_lat <= 90.000000),
    venue_lng NUMERIC(10,6) NOT NULL CHECK (venue_lng >= -180.000000 AND venue_lng <= 180.000000),
    scheduled_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_events_creator_id ON events (creator_id);
CREATE INDEX idx_events_type_schedule ON events (event_type, scheduled_at);
