-- Tabel kontak untuk core-manager-api.
-- Dijalankan otomatis (idempotent) saat startup oleh app.go, namun disimpan
-- di sini sebagai referensi/migrasi manual.

CREATE TABLE IF NOT EXISTS public.contacts (
    contact_id   uuid PRIMARY KEY,
    account_id   uuid NOT NULL,            -- relasi ke public.whatsapp_accounts.account_id
    user_id      uuid NOT NULL,
    name         varchar(100) NOT NULL,
    phone_number varchar(20) NOT NULL,
    email        varchar(100),
    notes        text,
    is_active    boolean NOT NULL DEFAULT true,
    created_at   timestamptz NOT NULL DEFAULT now(),
    created_by   varchar(50),
    updated_at   timestamptz,
    deleted_at   timestamptz
);

CREATE INDEX IF NOT EXISTS idx_contacts_account_id
    ON public.contacts (account_id)
    WHERE deleted_at IS NULL;
