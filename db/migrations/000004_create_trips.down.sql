-- Overtake — Speed Tracker & Trip Ranking App
-- SPDX-License-Identifier: UNLICENSED

DROP INDEX IF EXISTS idx_trips_leaderboard_eligible;
DROP INDEX IF EXISTS idx_trips_vehicle_id;
DROP INDEX IF EXISTS idx_trips_user_date;
DROP TABLE IF EXISTS trips;
