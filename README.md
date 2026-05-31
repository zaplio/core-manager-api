# core-manager-api

REST API untuk **mengelola akun WhatsApp, kontak, tag, dan segmen** (CRUD), terhubung ke PostgreSQL. Mengikuti arsitektur aplikasi Zaplio lain (cmd / internal{app,handler,provider,repository,service} / model / util, pakai `zaplio/shared` untuk logger).

## Menjalankan
```bash
go run ./cmd            # atau: go build ./... && ./core-manager-api
```
Konfigurasi di `config.yaml` (port default **8003**, kredensial Postgres). Saat startup, tabel `public.contacts`, `public.tags`, `public.contact_tags`, dan `public.segments` dipastikan ada (idempotent, lihat `migrations/`). Tabel `public.whatsapp_accounts` diasumsikan sudah ada.

## Response envelope
Semua response memakai envelope:
```json
{ "status": true, "message": "...", "data": {} }
{ "status": false, "error": { "code": "1005", "message": "..." } }
```
Kode error: `1002` validation, `1003` database, `1004` internal, `1005` not found.

## Endpoint

### Health
- `GET /ping`

### Accounts (`/api/v1/accounts`) — tabel `public.whatsapp_accounts`
| Method | Path | Body / Query | Keterangan |
|---|---|---|---|
| POST | `/api/v1/accounts` | `{ user_id*, account_name*, account_alias?, phone_number?, created_by? }` | Buat akun (account_id di-generate, connect_status=`disconnected`, is_active=true) |
| GET | `/api/v1/accounts` | `?user_id=` (opsional) | List akun (soft-deleted dikecualikan) |
| GET | `/api/v1/accounts/:id` | — | Detail akun |
| PUT | `/api/v1/accounts/:id` | `{ account_name?, account_alias?, phone_number? }` | Update akun |
| DELETE | `/api/v1/accounts/:id` | — | Soft delete (set deleted_at, is_active=false) |

### Contacts (`/api/v1/contacts`) — tabel `public.contacts`
| Method | Path | Body / Query | Keterangan |
|---|---|---|---|
| POST | `/api/v1/contacts` | `{ account_id*, user_id*, name*, phone_number*, email?, notes?, created_by? }` | Buat kontak |
| GET | `/api/v1/contacts` | `?account_id=` (opsional) | List kontak |
| GET | `/api/v1/contacts/:id` | — | Detail kontak |
| PUT | `/api/v1/contacts/:id` | `{ name?, phone_number?, email?, notes? }` | Update kontak |
| DELETE | `/api/v1/contacts/:id` | — | Soft delete |
| GET | `/api/v1/contacts/:id/tags` | — | List tag yang dimiliki kontak |
| POST | `/api/v1/contacts/:id/tags` | `{ tag_id* }` | Tambahkan tag ke kontak (idempotent) |
| DELETE | `/api/v1/contacts/:id/tags/:tagId` | — | Hapus tag dari kontak |

### Tags (`/api/v1/tags`) — tabel `public.tags`
| Method | Path | Body / Query | Keterangan |
|---|---|---|---|
| POST | `/api/v1/tags` | `{ user_id*, name*, color? }` | Buat tag |
| GET | `/api/v1/tags` | `?user_id=*` | List tag berdasarkan user_id |
| GET | `/api/v1/tags/:id` | — | Detail tag |
| PUT | `/api/v1/tags/:id` | `{ name?, color? }` | Update tag |
| DELETE | `/api/v1/tags/:id` | — | Soft delete |

### Segments (`/api/v1/segments`) — tabel `public.segments`
| Method | Path | Body / Query | Keterangan |
|---|---|---|---|
| POST | `/api/v1/segments` | `{ user_id*, name*, description?, conditions? }` | Buat segmen |
| GET | `/api/v1/segments` | `?user_id=*` | List segmen (dengan member_count) |
| GET | `/api/v1/segments/:id` | — | Detail segmen (dengan member_count) |
| PUT | `/api/v1/segments/:id` | `{ name?, description?, conditions? }` | Update segmen |
| DELETE | `/api/v1/segments/:id` | — | Soft delete |
| POST | `/api/v1/segments/preview` | `{ user_id*, conditions }` | Hitung kontak yang cocok (live) → `{ count }` |

**Format `conditions`:**
```json
{
  "match": "all",
  "rules": [
    { "field": "name", "operator": "contains", "value": "Budi" },
    { "field": "tag",  "operator": "has",      "value": "<tag_id>" }
  ]
}
```
- `match`: `"all"` (AND) atau `"any"` (OR)
- `field`: `name`, `phone_number`, `email`, `tag`
- `operator`: `eq`, `contains` (untuk field teks); `has` (khusus `tag`)

`*` = wajib.
