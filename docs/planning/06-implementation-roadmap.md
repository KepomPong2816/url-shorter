# 06 — Roadmap Implementasi, Pengujian & Mitigasi Risiko

## 1. Roadmap Implementasi Bertahap (6 Fase)

### Fase 1: Migrasi ke MySQL 8.x, Konfigurasi Go 1.27.4 & Autentikasi Web
**Tujuan:** Menyiapkan fondasi database MySQL dan sistem login/registrasi pengguna yang berfungsi penuh.
- **Perubahan & File Utama:**
  - `bootstrap/app.go`: Ganti `postgres.Driver` ke `mysql.Driver`, atur `APIPrefix: "/api/v1"`, aktifkan `EncryptHistory: true`, dan tambahkan `auth.user` serta `appUrl` di `share`.
  - `.env` & `.env.example`: Perbarui `DATABASE_URL` ke format `mysql://...`.
  - `database/migrations/`: Evaluasi migrasi awal agar kompatibel dengan aturan MySQL (1 perubahan tabel per file migrasi).
  - `handlers/sessions/`, `handlers/registrations/`, `routes/web.go`.
  - `resources/js/layouts/GuestLayout.tsx`, `resources/js/pages/Auth/Login.tsx`, `Auth/Register.tsx`.
- **Definition of Done (DoD):**
  - `laravel migrate` berhasil dijalankan pada MySQL 8.x.
  - Pengguna dapat mendaftar, login, remember me, dan logout; test `auth_test.go` lulus.

### Fase 2: Core URL Shortener, Guest Flow & Cached Redirect
**Tujuan:** Menyediakan alur pemendekan URL untuk Guest & User, custom alias, masa berlaku, klaim link tamu, serta redirect publik `/{code}`.
- **Perubahan & File Utama:**
  - `database/migrations/*_create_links_table.go` + registrasi di `migrations.All`.
  - `models/link.go` (struct + policies `ViewLink`, `UpdateLink`, `DeleteLink`) & `database/factories/link.go`.
  - `rules/reserved_slug.go`, `rules/safe_url.go`.
  - `actions/links.go` (generate slug 7-char, create/update/delete, claim guest links, cache invalidation).
  - `handlers/welcome/`, `handlers/dashboard/`, `handlers/links/`, `handlers/redirects/`.
  - `resources/js/pages/Welcome.tsx`, `Dashboard/Index.tsx`, `Links/Index.tsx`, `Links/Expired.tsx`, `components/ShortenerHeroForm.tsx`, `LinkFormModal.tsx`.
- **Definition of Done (DoD):**
  - Guest dan User dapat membuat tautan acak maupun custom alias.
  - Redirect `/{code}` mengembalikan `302 Found` dari cache setelah akses pertama, dan `410` saat kedaluwarsa.
  - Klaim link tamu berjalan otomatis saat register/login.

### Fase 3: Kontrol Akses Tautan (Toggle Status & Password) & QR Code
**Tujuan:** Memberikan fitur kontrol status aktif/nonaktif, proteksi password per link, dan generator QR Code SVG/PNG.
- **Perubahan & File Utama:**
  - `go.mod`: Tambah dependensi QR Code Go (mis. `github.com/skip2/go-qrcode` atau generator QR SVG+PNG ringan).
  - `actions/qrcodes.go`.
  - `handlers/linkstatus/`, `handlers/linkunlocks/`, `handlers/linkqrcodes/`.
  - `resources/js/pages/Links/Unlock.tsx`, `Links/Inactive.tsx`, `components/QRCodeModal.tsx`.
- **Definition of Done (DoD):**
  - Toggle status memblokir redirect secara instan (cache terinvalidasi) dengan mempertahankan data klik.
  - Link berpassword mengarahkan ke `/unlock/{code}`, memverifikasi bcrypt dengan rate limit, dan membuka akses di session.
  - QR Code SVG dan PNG dapat dipratinjau serta diunduh dengan valid.

### Fase 4: Mesin Analitik, Queue Worker & Export CSV
**Tujuan:** Mencatat setiap klik secara asinkron tanpa membebani redirect, menampilkan dasbor analitik lengkap, dan menyediakan Export CSV.
- **Perubahan & File Utama:**
  - `database/migrations/*_create_link_clicks_table.go` + registrasi di `migrations.All`.
  - `models/link_click.go` & `database/factories/link_click.go`.
  - `actions/analytics.go` (UA parser, referer/UTM classifier, salted IP hash, query agregasi time-series/device/traffic, CSV writer dengan proteksi formula injection).
  - `jobs/record_click.go` + registrasi di `jobs.All`.
  - `handlers/linkexports/` + update `handlers/dashboard/` dan `handlers/links/` (`Show`).
  - `package.json`: Tambah `lucide-react` dan `recharts`.
  - `resources/js/pages/Links/Show.tsx`, `components/AnalyticsCharts.tsx`, `StatsCard.tsx`.
- **Definition of Done (DoD):**
  - Redirect mengirim `jobs.RecordClick` ke queue tanpa memblokir response `302`.
  - Dasbor `Links/Show` menampilkan grafik waktu, perangkat/browser/OS, serta asal trafik/referrer/UTM dengan filter periode & bot.
  - Export CSV mengunduh seluruh baris terfilter dengan aman.

### Fase 5: REST API v1 & Manajemen API Token
**Tujuan:** Membuka integrasi programatik yang aman menggunakan Bearer Token.
- **Perubahan & File Utama:**
  - `database/migrations/*_create_api_tokens_table.go` + registrasi di `migrations.All`.
  - `models/api_token.go` & `database/factories/api_token.go`.
  - `actions/apitokens.go`.
  - `handlers/apitokens/`, `handlers/apilinks/`, `handlers/apilinkstats/`.
  - `routes/api.go`.
  - `resources/js/pages/Tokens/Index.tsx`.
- **Definition of Done (DoD):**
  - Token hanya tampil sekali saat dibuat dan disimpan sebagai hash SHA-256.
  - Guard `auth.Via(apitokens.User)` melindungi seluruh endpoint `/api/v1` dengan rate limit `60 req/menit`.
  - CRUD link, statistik analitik, dan unduh QR Code via API berjalan sesuai kontrak JSON.

### Fase 6: Scheduled Maintenance, Hardening & Verifikasi Akhir
**Tujuan:** Menyelesaikan pemeliharaan otomatis, audit keamanan, dan cakupan pengujian menyeluruh.
- **Perubahan & File Utama:**
  - `commands/prune_expired_links.go`, `commands/commands.go`, `commands/schedule.go`.
  - `database/seeders/demo_seeder.go`, `database/seeders/seeders.go`.
  - Audit ulang index MySQL, header keamanan, dan seluruh test suite di `tests/feature/`.
- **Definition of Done (DoD):**
  - `go vet ./...`, `go test ./...`, `npm run types:check`, `npm run check`, dan `npm run build` semuanya lulus tanpa error.

---

## 2. Strategi Pengujian (`tests/feature/`)

Seluruh pengujian mengikuti panduan `testing-laravel-go-apps`:
- Menggunakan `tests.New(t)` dengan `laraveltest.RefreshDatabase` (diatur terhadap MySQL test database melalui `DATABASE_URL`).
- Menggunakan `queuetest.New(client)` saat menguji redirect agar bisa memverifikasi `jobs.RecordClick` ter-push tanpa menjalankan worker terpisah, serta `client.Attempt(jobs.RecordClick{...})` di test job terpisah.
- Menggunakan `client.Travel(...)` / `client.Freeze()` untuk menguji kedaluwarsa link dan agregasi analitik lintas rentang hari.

| File Test | Fokus Pengujian |
| --- | --- |
| `tests/feature/auth_test.go` | Register, login, invalid credentials, logout, rate limit login, redirect guest & auth |
| `tests/feature/links_test.go` | Guest shorten (maks 30 hari, rate limit), klaim guest link saat login/register, CRUD user link, validasi URL & reserved slug, isolasi `404` lintas tenant |
| `tests/feature/redirects_test.go` | Redirect `302`, cache hit/miss & invalidasi saat update, halaman `410` expired (via `client.Travel`), `404` slug tidak ada, dispatch `jobs.RecordClick` |
| `tests/feature/link_status_test.go` | Toggle aktif/nonaktif, isolasi tenant, efek ke redirect publik |
| `tests/feature/link_unlock_test.go` | Redirect ke `/unlock/{code}`, password salah `422`, password benar membuka akses & mencatat klik, rate limit brute-force `429` |
| `tests/feature/link_qr_test.go` | Output `image/svg+xml` & `image/png` untuk web dan public guest QR, validasi otorisasi |
| `tests/feature/record_click_job_test.go` | Eksekusi langsung `client.Attempt(jobs.RecordClick{...})`: parsing mobile/desktop/bot, klasifikasi direct/social/search/UTM, IP hash, increment `click_count` |
| `tests/feature/analytics_test.go` | Query agregasi `Links/Show` dengan filter `24h`/`7d`/`30d`, `exclude_bots`, verifikasi unique visitors |
| `tests/feature/link_exports_test.go` | Header download CSV, isi kolom, filter tanggal, sanitasi CSV formula injection (`=`, `+`, `-`, `@`), isolasi `404` |
| `tests/feature/api_tokens_test.go` | Pembuatan token (plaintext hanya sekali, hash di DB), pencabutan token, isolasi `404` |
| `tests/feature/api_links_test.go` | Auth Bearer `401` (tanpa token/token expired), CRUD `/api/v1/links`, stats & QR via API, validasi `422` PATCH parsial, rate limit `429` |

---

## 3. Panduan Setup Lingkungan Lokal

### 3.1 Prasyarat
- **Go**: `1.27.4` (terverifikasi: `go version go1.27.4 windows/amd64`)
- **MySQL**: MySQL `8.0+` (lokal atau Docker container)
- **Node.js**: `^22.18.0 || ^24.11.0 || >=26.0.0` & npm

### 3.2 Langkah Menjalankan Secara Lokal (Saat Fase Implementasi Dimulai)
1. Buat database MySQL:
   ```sql
   CREATE DATABASE url_shortener CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   CREATE DATABASE url_shortener_test CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```
2. Atur `DATABASE_URL` pada `.env`:
   ```ini
   DATABASE_URL=mysql://root:password@127.0.0.1:3306/url_shortener?parseTime=true&loc=UTC
   ```
3. Install dependensi Go & JS lalu jalankan migrasi:
   ```sh
   go mod tidy
   npm install
   go run . migrate
   ```
4. Jalankan server dev, queue worker, dan Vite secara bersamaan:
   ```sh
   npm run dev
   ```

### 3.3 Perintah Verifikasi Rutin
```sh
go vet ./...
DATABASE_URL=mysql://root:password@127.0.0.1:3306/url_shortener_test go test ./...
npm run types:check
npm run check
npm run build
```

---

## 4. Daftar Risiko Teknis & Mitigasi

| Risiko | Dampak | Strategi Mitigasi |
| --- | --- | --- |
| **Implicit DDL Commit pada MySQL** | Jika satu file migrasi membuat banyak tabel dan gagal di tabel kedua, tabel pertama tetap ter-commit dan status migrasi tidak sinkron | Pisahkan **1 perubahan tabel per file migrasi**; uji `migrate:fresh` sejak Fase 1 pada MySQL lokal |
| **Tabrakan Slug Acak & Race Condition** | Dua request menghasilkan slug acak yang sama secara bersamaan | Gunakan `UNIQUE INDEX` pada `links.slug` dan loop *retry* (maks 5 kali) saat mendeteksi `db.IsUniqueViolation(err)` |
| **Cache Stale Setelah Edit / Nonaktif / Hapus** | Pengunjung tetap ter-redirect ke URL lama atau link yang sudah dimatikan | Panggil `actions.InvalidateLinkCache` pada setiap operasi update, status toggle, password change, dan delete |
| **Trafik Bot Mengotori Analitik** | Angka klik melonjak tidak akurat oleh crawler preview link (WhatsApp/Telegram/Googlebot) | Deteksi bot saat parsing User-Agent (`is_bot = true`), sediakan filter `exclude_bots=true` secara default di UI & API |
| **CSV Formula Injection** | Sel CSV berisi `=cmd|...` dari referrer/UTM dapat dieksekusi oleh Excel | Tambahkan apostrof `'` di awal string yang diawali `=`, `+`, `-`, `@`, `\t`, `\r` sebelum menulis CSV |
| **Open Redirect / Redirect Loop / Phishing** | Tautan pendek disalahgunakan mengarah ke skema `javascript:` atau memanggil dirinya sendiri berulang | Wajib validasi skema `http`/`https`, blokir hostname milik `APP_URL`, dan terapkan rate limit pembuatan link |
| **Race Condition Increment `click_count`** | Beberapa worker paralel menimpa angka klik jika membaca lalu menulis nilai absolut | Gunakan ekspresi atomik `UPDATE links SET click_count = click_count + 1, last_clicked_at = ? WHERE id = ?` |
