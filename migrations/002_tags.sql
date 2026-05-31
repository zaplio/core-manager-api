-- Tabel tags dan contact_tags untuk core-manager-api.
-- Dijalankan otomatis (idempotent) saat startup oleh app.go, namun disimpan
-- di sini sebagai referensi/migrasi manual.

CREATE TABLE IF NOT EXISTS public.tags (
    tag_id     uuid PRIMARY KEY,
    user_id    uuid         NOT NULL,
    name       varchar(50)  NOT NULL,
    color      varchar(20),
    created_at timestamptz  NOT NULL DEFAULT now(),
    created_by varchar(50),
    updated_at timestamptz,
    deleted_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_tags_user_id
    ON public.tags (user_id)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS public.contact_tags (
    contact_id uuid        NOT NULL,
    tag_id     uuid        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (contact_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_contact_tags_tag_id
    ON public.contact_tags (tag_id);
