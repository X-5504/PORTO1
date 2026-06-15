-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

CREATE TABLE subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform TEXT NOT NULL DEFAULT 'google_play' CHECK (platform IN ('google_play')),
    purchase_token TEXT NOT NULL UNIQUE,
    product_id TEXT NOT NULL,
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0.00),
    currency_code CHAR(3) NOT NULL CHECK (currency_code = upper(currency_code)),
    status TEXT NOT NULL CHECK (status IN ('active', 'expired', 'canceled', 'pending', 'grace')),
    started_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    last_verified_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_subscriptions_time_order CHECK (expires_at > started_at)
);

CREATE INDEX idx_subscriptions_user ON subscriptions (user_id, status, expires_at);
CREATE UNIQUE INDEX idx_subscriptions_one_entitled_per_user ON subscriptions (user_id) WHERE status IN ('active', 'grace');
