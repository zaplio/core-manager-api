-- Tabel segments untuk core-manager-api.
-- Dijalankan otomatis (idempotent) saat startup oleh app.go, namun disimpan
-- di sini sebagai referensi/migrasi manual.

CREATE TABLE IF NOT EXISTS public.segments (
    segment_id  uuid         PRIMARY KEY,
    user_id     uuid         NOT NULL,
    name        varchar(100) NOT NULL,
    description text,
    conditions  jsonb        NOT NULL DEFAULT '{}',
    created_at  timestamptz  NOT NULL DEFAULT now(),
    created_by  varchar(50),
    updated_at  timestamptz,
    deleted_at  timestamptz
);

CREATE INDEX IF NOT EXISTS idx_segments_user_id
    ON public.segments (user_id)
    WHERE deleted_at IS NULL;
