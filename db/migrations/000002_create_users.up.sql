-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL UNIQUE CHECK (length(username) BETWEEN 3 AND 40),
    email CITEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name TEXT CHECK (display_name IS NULL OR length(display_name) BETWEEN 1 AND 80),
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    tier TEXT NOT NULL DEFAULT 'free' CHECK (tier IN ('free', 'premium')),
    home_city TEXT CHECK (home_city IS NULL OR length(home_city) BETWEEN 1 AND 120),
    home_region TEXT CHECK (home_region IS NULL OR length(home_region) BETWEEN 1 AND 120),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_home_city_region ON users (lower(home_city), lower(home_region));
