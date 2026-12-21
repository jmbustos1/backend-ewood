-- "¿Volverá a usar el scooter?" (T-0074).
-- trips: respuesta del usuario al terminar el viaje.
-- scooters: datos del último viaje terminado y la hora límite para el triage
-- de operaciones. Sin respuesta = reuse_intent NULL y reuse_deadline_at NULL.
-- TIMESTAMPTZ para comparar contra now() sin ambigüedad de zona horaria.

ALTER TABLE trips
    ADD COLUMN IF NOT EXISTS reuse_intent VARCHAR(16),
    ADD COLUMN IF NOT EXISTS reuse_intent_at TIMESTAMPTZ;

ALTER TABLE scooters
    ADD COLUMN IF NOT EXISTS last_trip_id INTEGER,
    ADD COLUMN IF NOT EXISTS last_trip_user_id INTEGER,
    ADD COLUMN IF NOT EXISTS last_trip_ended_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS reuse_intent VARCHAR(16),
    ADD COLUMN IF NOT EXISTS reuse_deadline_at TIMESTAMPTZ;

-- El triage pide "vencidos" y "por vencer": va directo por este índice.
CREATE INDEX IF NOT EXISTS idx_scooters_reuse_deadline
    ON scooters (reuse_deadline_at)
    WHERE last_trip_id IS NOT NULL;
