DROP INDEX IF EXISTS idx_scooters_reuse_deadline;
ALTER TABLE scooters
    DROP COLUMN IF EXISTS reuse_deadline_at,
    DROP COLUMN IF EXISTS reuse_intent,
    DROP COLUMN IF EXISTS last_trip_ended_at,
    DROP COLUMN IF EXISTS last_trip_user_id,
    DROP COLUMN IF EXISTS last_trip_id;
ALTER TABLE trips
    DROP COLUMN IF EXISTS reuse_intent_at,
    DROP COLUMN IF EXISTS reuse_intent;
