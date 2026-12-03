# 03 — Desain Database (MySQL 8.x) & Model Go

## 1. Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    users ||--o{ links : "owns"
    users ||--o{ api_tokens : "has_many"
    links ||--o{ link_clicks : "has_many"

    users {
        bigint id PK
        varchar name
        varchar email UK
        timestamp email_verified_at
        varchar password
        varchar remember_token
        datetime created_at
        datetime updated_at
    }

    links {
        bigint id PK
        bigint user_id FK "nullable"
        varchar guest_token "nullable"
        varchar slug UK
        text original_url
        varchar title "nullable"
        boolean is_custom_alias
        boolean is_active
        varchar password_hash "nullable"
        datetime expires_at "nullable"
        bigint click_count
        datetime last_clicked_at "nullable"
        datetime created_at
        datetime updated_at
    }

    link_clicks {
        bigint id PK
        bigint link_id FK
        datetime clicked_at
        char ip_hash
        text referer_url "nullable"
        varchar referer_host "nullable"
        varchar traffic_source
        varchar utm_source "nullable"
        varchar utm_medium "nullable"
        varchar utm_campaign "nullable"
        text user_agent "nullable"
        varchar device_type
        varchar browser
        varchar os
        boolean is_bot
    }

    api_tokens {
        bigint id PK
        bigint user_id FK
        varchar name
        char token_hash UK
        varchar token_prefix
        datetime last_used_at "nullable"
        datetime expires_at "nullable"
        datetime created_at
        datetime updated_at
    }
```

---

## 2. Spesifikasi Tabel Database (MySQL 8.x)

Semua tabel aplikasi menggunakan engine **`InnoDB`**, charset **`utf8mb4`**, dan collation **`utf8mb4_unicode_ci`**, serta presisi waktu 6 digit (`datetime(6)` / `Timestamp` default Laravel for Go).

### 2.1 Tabel Bawaan Framework
Sudah tersedia melalui migrasi awal dan helper framework:
- `users` — akun pengguna (`0001_01_01_000000_create_users_table`)
- `sessions` — penyimpanan session web (`session.CreateTable`)
- `cache` & `cache_locks` — cache & atomic locks (`cache.CreateTables`)
- `jobs` & `failed_jobs` — antrean job & job gagal (`queue.CreateTables`)

> **Penting (Khusus MySQL DDL):** Pada MySQL, pernyataan DDL (`CREATE TABLE`, `ALTER TABLE`) melakukan *implicit commit* sehingga tidak bisa di-rollback dalam satu transaksi migrasi jika gagal di tengah. Oleh karena itu, **setiap tabel baru (`links`, `link_clicks`, `api_tokens`) wajib dibuat pada file migrasi terpisah (1 perubahan tabel per file)**. Untuk migrasi awal `createUsersTable` yang memanggil `schema.Create("users")` dan `session.CreateTable`, periksa kompatibilitasnya saat menjalankan `migrate` di MySQL dan pisahkan jika diperlukan sebelum deploy pertama.

### 2.2 Tabel `links`

| Kolom | Tipe MySQL | Nullable | Default | Index / Constraint | Keterangan |
| --- | --- | --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | NO | Auto Increment | `PRIMARY KEY` | ID internal tautan |
| `user_id` | `BIGINT UNSIGNED` | YES | `NULL` | `FK -> users.id` (`ON DELETE CASCADE`), `INDEX(user_id, created_at)` | `NULL` untuk tautan milik Guest sebelum diklaim |
| `guest_token` | `VARCHAR(64)` | YES | `NULL` | `INDEX(guest_token)` | Token sesi untuk melacak & mengklaim link tamu |
| `slug` | `VARCHAR(64)` | NO | - | `UNIQUE INDEX` | Kode pendek / custom alias (disimpan lowercase) |
| `original_url` | `TEXT` | NO | - | - | URL tujuan asli (`http`/`https`, maks 2048 char) |
| `title` | `VARCHAR(255)` | YES | `NULL` | - | Label/judul opsional agar mudah dicari di dasbor |
| `is_custom_alias` | `TINYINT(1)` | NO | `0` | - | Penanda apakah slug dibuat manual atau acak |
| `is_active` | `TINYINT(1)` | NO | `1` | - | Status aktif/nonaktif (*toggle*) |
| `password_hash` | `VARCHAR(255)` | YES | `NULL` | - | Hash `bcrypt` jika tautan diproteksi password |
| `expires_at` | `DATETIME(6)` | YES | `NULL` | `INDEX(expires_at)` | Batas waktu kedaluwarsa UTC; `NULL` = permanen |
| `click_count` | `BIGINT UNSIGNED` | NO | `0` | - | Counter klik terdenormalisasi untuk performa daftar |
| `last_clicked_at` | `DATETIME(6)` | YES | `NULL` | - | Waktu klik terakhir dalam UTC |
| `created_at` | `DATETIME(6)` | YES | `NULL` | - | Waktu pembuatan |
| `updated_at` | `DATETIME(6)` | YES | `NULL` | - | Waktu pembaruan terakhir |

### 2.3 Tabel `link_clicks`

| Kolom | Tipe MySQL | Nullable | Default | Index / Constraint | Keterangan |
| --- | --- | --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | NO | Auto Increment | `PRIMARY KEY` | ID catatan klik |
| `link_id` | `BIGINT UNSIGNED` | NO | - | `FK -> links.id` (`ON DELETE CASCADE`) | Tautan yang diklik |
| `clicked_at` | `DATETIME(6)` | NO | - | `INDEX(link_id, clicked_at)` | Timestamp klik UTC saat request diterima |
| `ip_hash` | `CHAR(64)` | NO | - | `INDEX(link_id, ip_hash, clicked_at)` | SHA-256 hash IP pengunjung untuk unique visitor |
| `referer_url` | `TEXT` | YES | `NULL` | - | Header `Referer` lengkap (maks 500 char) |
| `referer_host` | `VARCHAR(255)` | YES | `NULL` | `INDEX(link_id, referer_host)` | Hostname asal trafik (mis. `instagram.com`) |
| `traffic_source` | `VARCHAR(32)` | NO | `'direct'` | `INDEX(link_id, traffic_source, clicked_at)` | Kategori: `direct`, `search`, `social`, `email`, `referral`, `utm` |
| `utm_source` | `VARCHAR(100)` | YES | `NULL` | - | Parameter `utm_source` |
| `utm_medium` | `VARCHAR(100)` | YES | `NULL` | - | Parameter `utm_medium` |
| `utm_campaign` | `VARCHAR(100)` | YES | `NULL` | - | Parameter `utm_campaign` |
| `user_agent` | `TEXT` | YES | `NULL` | - | String User-Agent (dipotong aman maks 512 char) |
| `device_type` | `VARCHAR(20)` | NO | `'unknown'` | `INDEX(link_id, device_type, clicked_at)` | Kategori: `desktop`, `mobile`, `tablet`, `bot`, `unknown` |
| `browser` | `VARCHAR(64)` | NO | `'Unknown'` | - | Nama browser hasil parsing |
| `os` | `VARCHAR(64)` | NO | `'Unknown'` | - | Nama sistem operasi hasil parsing |
| `is_bot` | `TINYINT(1)` | NO | `0` | `INDEX(link_id, is_bot, clicked_at)` | Penanda trafik bot/crawler |

### 2.4 Tabel `api_tokens`

| Kolom | Tipe MySQL | Nullable | Default | Index / Constraint | Keterangan |
| --- | --- | --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | NO | Auto Increment | `PRIMARY KEY` | ID token |
| `user_id` | `BIGINT UNSIGNED` | NO | - | `FK -> users.id` (`ON DELETE CASCADE`), `INDEX(user_id)` | Pemilik token |
| `name` | `VARCHAR(100)` | NO | - | - | Label token (mis. `"CLI Prod"`) |
| `token_hash` | `CHAR(64)` | NO | - | `UNIQUE INDEX` | SHA-256 hex digest dari token |
| `token_prefix` | `VARCHAR(16)` | NO | - | - | 12 karakter awal token untuk tampilan UI (mis. `lrv_9fA2...`) |
| `last_used_at` | `DATETIME(6)` | YES | `NULL` | - | Terakhir dipakai memanggil API |
| `expires_at` | `DATETIME(6)` | YES | `NULL` | - | Kedaluwarsa token (opsional) |
| `created_at` | `DATETIME(6)` | YES | `NULL` | - | Waktu dibuat |
| `updated_at` | `DATETIME(6)` | YES | `NULL` | - | Waktu diperbarui |

---

## 3. Pertimbangan Khusus MySQL 8.x & Laravel for Go

1. **Tidak Menggunakan `RETURNING` Clause**: MySQL tidak mendukung `INSERT ... RETURNING`. Saat insert dengan query builder, gunakan `InsertGetID` atau `model.Create(ctx, &record)` (yang membaca `LastInsertId()` secara internal).
2. **Case-Sensitivity Slug**: Collation `utf8mb4_unicode_ci` bersifat *case-insensitive*, sehingga `Promo` dan `promo` dianggap sama oleh `UNIQUE INDEX`. Aplikasi tetap menormalisasi seluruh slug ke huruf kecil (`strings.ToLower`) saat validasi & penyimpanan agar konsisten antara cache key, URL, dan database.
3. **Strategi Indeks & Query Analitik**:
   - Semua query analitik selalu memfilter `link_id = ?` dan rentang `clicked_at BETWEEN ? AND ?` terlebih dahulu agar MySQL menggunakan *composite index* `(link_id, clicked_at)` atau `(link_id, is_bot, clicked_at)`.
   - Jika skala klik di masa depan melampaui puluhan juta baris, arsitektur ini siap ditingkatkan dengan tabel agregasi harian `link_daily_stats` atau *range partitioning* per bulan pada `link_clicks` tanpa mengubah kontrak API maupun UI.
4. **Update Atomic Counter**: `jobs.RecordClick` menambah `click_count` secara atomik dengan `UPDATE links SET click_count = click_count + 1, last_clicked_at = ? WHERE id = ?` agar bebas *race condition* ketika beberapa klik masuk bersamaan.

---

## 4. Desain Model Go, Relasi & Authorization Policies

### 4.1 `models/link.go`
```go
package models

import (
	"time"

	"go.laravel.com/auth"
)

type Link struct {
	ID            int64      `json:"id"`
	UserID        *int64     `json:"user_id"`
	GuestToken    *string    `json:"-"`
	Slug          string     `json:"slug"`
	OriginalURL   string     `json:"original_url"`
	Title         *string    `json:"title"`
	IsCustomAlias bool       `json:"is_custom_alias" db:",default"`
	IsActive      bool       `json:"is_active" db:",default"`
	PasswordHash  *string    `json:"-"`
	ExpiresAt     *time.Time `json:"expires_at"`
	ClickCount    int64      `json:"click_count" db:",default"`
	LastClickedAt *time.Time `json:"last_clicked_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	User   *User       `json:"user,omitzero" model:"belongs_to"`
	Clicks []LinkClick `json:"clicks,omitzero" model:"has_many"`
}

func ViewLink(link *Link) auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(link.UserID != nil && *link.UserID == user.ID)
	}
}

func UpdateLink(link *Link) auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(link.UserID != nil && *link.UserID == user.ID)
	}
}

func DeleteLink(link *Link) auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(link.UserID != nil && *link.UserID == user.ID)
	}
}
```
> **Catatan JSON Output:** Untuk menghindari pengiriman `PasswordHash`, field tersebut diberi tag `json:"-"`, sedangkan status apakah link terproteksi dikirim melalui DTO/properti eksplisit `has_password: bool` pada response handler/API.

### 4.2 `models/link_click.go`
- Struct `LinkClick` berisi seluruh kolom `link_clicks` beserta konstanta enum string `DeviceDesktop`, `DeviceMobile`, `DeviceTablet`, `DeviceBot`, `DeviceUnknown` dan `SourceDirect`, `SourceSearch`, `SourceSocial`, `SourceEmail`, `SourceReferral`, `SourceUTM`.
- Relasi `Link *Link` dengan tag `model:"belongs_to"`.

### 4.3 `models/api_token.go`
- Struct `APIToken` dengan `TokenHash string` bertag `json:"-"` agar hash token tidak pernah terekspos ke frontend atau response API.
- Policy `DeleteAPIToken(token *APIToken) auth.Ability[User]` memastikan `token.UserID == user.ID`.

---

## 5. Rencana Factories & Seeders

| File | Tujuan |
| --- | --- |
| `database/factories/link.go` | Factory `Link` dengan named states: `Guest()`, `Inactive()`, `Expired()`, `WithPassword(pw)`, `CustomAlias(slug)` |
| `database/factories/link_click.go` | Factory `LinkClick` untuk menghasilkan distribusi waktu, perangkat, dan asal trafik realistis pada test |
| `database/factories/api_token.go` | Factory `APIToken` dengan generator token + SHA-256 hash untuk pengujian API |
| `database/seeders/demo_seeder.go` | Seeder lokal opsional (user demo, 10 link dengan variasi status/expiry/password, dan ~300 klik tersebar 30 hari terakhir) |
