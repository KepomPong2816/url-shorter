# Dokumentasi Planning — Aplikasi Web URL Shortener

> **Status:** Selesai Diimplementasikan  
> **Target Tech Stack:** Go 1.27.4, Laravel for Go (`go.laravel.com v0.1.1`), MySQL 8.x (`go.laravel.com/db/mysql`), Inertia v3 (`@inertiajs/react`), React 19, TypeScript 5.9, Tailwind CSS v4, Vite Plus

---

## Ringkasan Eksekutif

Aplikasi **URL Shortener** adalah layanan pemendek tautan berbasis web yang memungkinkan pengguna mengonversi URL panjang dan kompleks menjadi tautan pendek yang rapi, mudah diingat, dan siap dibagikan di berbagai platform.

Selain fungsi pemendekan dasar dan pengalihan (*redirect*) berlatensi rendah, aplikasi ini dirancang untuk mendukung:

1. **Kustomisasi Alias (*Custom Slug*)** dengan normalisasi huruf kecil, validasi karakter aman, dan perlindungan *reserved slugs*.
2. **Pengaturan Masa Berlaku Tautan (*Link Expiration*)** dengan respons otomatis `404 Not Found` saat tautan kedaluwarsa (`410 Gone` untuk tautan nonaktif atau batas klik tercapai).
3. **Dasbor Analitik Komprehensif** untuk memantau performa klik berdasarkan **waktu** (*time-series* per jam/hari), **perangkat** (*desktop/mobile/tablet/bot*, *browser*, *OS*), dan **asal trafik** (*direct*, *search*, *social*, *email*, *referral*, parameter UTM, dan *top referrers*), lengkap dengan estimasi pengunjung unik berbasis hash IP yang ramah privasi.
4. **QR Code Otomatis** untuk setiap tautan pendek dengan pratinjau langsung serta unduhan format **SVG** dan **PNG**.
5. **Kontrol Akses Tautan**: *Toggle* aktif/nonaktif instan (`is_active`) dan **proteksi password** per tautan (`/unlock/{code}`).
6. **Export Laporan Analitik ke CSV** dengan dukungan filter rentang tanggal, filter bot, dan sanitasi formula CSV.
7. **REST API v1 (`/api/v1`)** dengan autentikasi *Bearer Token* untuk integrasi sistem eksternal (CRUD tautan, statistik analitik, dan QR Code).

---

## Model Akses Hybrid

Aplikasi menggunakan model akses **Hybrid** agar pengguna baru dapat langsung mencoba tanpa hambatan sambil memberikan fitur penuh bagi pengguna terdaftar:

- **Tamu (*Guest*)**: Dapat membuat tautan pendek langsung di *landing page* (slug acak atau custom alias opsional, masa berlaku maksimal 30 hari, *rate limit* ketat per IP, pratinjau QR Code instan, dan riwayat sementara berbasis session yang otomatis dapat diklaim saat mendaftar atau login).
- **Pengguna Terdaftar (*Authenticated User*)**: Mendapat akses penuh ke dasbor ringkasan, manajemen seluruh tautan (buat, edit, cari, filter, paginasi, hapus), masa berlaku fleksibel (atau tanpa batas waktu), *toggle* aktif/nonaktif, proteksi password, dasbor analitik detail, export CSV, dan manajemen API Token.
- **Klien API Eksternal (*API Client*)**: Berinteraksi dengan endpoint `/api/v1` secara *stateless* menggunakan API Token (`Authorization: Bearer <token>`).

---

## Ringkasan Tech Stack

| Lapisan | Teknologi & Paket | Catatan Konfigurasi |
| --- | --- | --- |
| **Bahasa & Runtime** | Go `1.27.4` (`go 1.27` di `go.mod`) | Terpasang pada target pengembangan Windows/Linux |
| **Framework Backend** | Laravel for Go (`go.laravel.com v0.1.1`) | Konvensi `AGENTS.md`, `bootstrap/app.go`, `routes/`, `handlers/`, `models/`, `actions/` |
| **Database Utama** | MySQL 8.x (`go.laravel.com/db/mysql`) | Menggantikan starter `postgres.Driver`; engine `InnoDB`, charset `utf8mb4` |
| **Cache & Rate Limiting** | `go.laravel.com/cache` & `go.laravel.com/rate` | Store `database` (default) atau `redis` untuk hot-path redirect & throttling |
| **Antrean (*Queue*)** | `go.laravel.com/queue` | Store `database` atau `redis` untuk pencatatan klik (`jobs.RecordClick`) secara asinkron |
| **Penjadwalan (*Scheduler*)** | `go.laravel.com/schedule` (`commands/schedule.go`) | Pemeliharaan & pembersihan tautan tamu kedaluwarsa secara berkala |
| **Frontend & Rendering** | Inertia v3 (`@inertiajs/react ^3.8.0`), React `19.3.0`, TypeScript `5.9.3` | Menggunakan `<Form>`, `<Link>`, shared props, dan TypeScript strict |
| **Styling & Build Tool** | Tailwind CSS v4 (`@tailwindcss/vite`), Vite Plus (`vp`) | Konfigurasi `@theme` di `resources/css/app.css` |

---

## Indeks Dokumen Planning

| No | Dokumen | Fokus Bahasan |
| --- | --- | --- |
| 01 | [01-product-requirements.md](./01-product-requirements.md) | Visi produk, persona & matriks hak akses Hybrid, kebutuhan fungsional (FR-01 s.d. FR-10), kebutuhan non-fungsional, dan diagram alur pengguna. |
| 02 | [02-system-architecture.md](./02-system-architecture.md) | Arsitektur sistem, adaptasi starter ke MySQL & Go 1.27.4, struktur paket Go, diagram sequence alur kritis, strategi caching, parsing analitik, dan keamanan. |
| 03 | [03-database-design.md](./03-database-design.md) | ERD, spesifikasi tabel MySQL 8.x, aturan migrasi *forward-only* 1 tabel per file, strategi indeks, desain model Go, relasi, policy, dan factory/seeder. |
| 04 | [04-api-and-routes.md](./04-api-and-routes.md) | Peta route web & REST API v1, daftar *reserved slugs*, kontrak JSON request/response, aturan `validation.For`, dan format export CSV. |
| 05 | [05-frontend-ui-ux.md](./05-frontend-ui-ux.md) | Arsitektur Inertia v3 + React, layout & struktur halaman, desain komponen UI, visualisasi grafik analitik, serta dependensi frontend minimal. |
| 06 | [06-implementation-roadmap.md](./06-implementation-roadmap.md) | Rencana implementasi bertahap (Fase 1–6), strategi pengujian `tests/feature/`, panduan setup lokal MySQL, dan mitigasi risiko teknis. |

---

## Ringkasan Fase Implementasi

1. **Fase 1 — Migrasi MySQL, Konfigurasi Go 1.27.4 & Autentikasi Web**: Mengganti driver database ke `mysql.Driver`, menyesuaikan migrasi dasar untuk MySQL, serta membangun alur Login, Register, dan Logout.
2. **Fase 2 — Core URL Shortener & Redirect Cepat**: Membangun tabel `links`, pembuatan tautan untuk Guest & User, custom alias, masa berlaku (`expires_at`), klaim tautan tamu saat login/daftar, dan redirect `GET /{code}` dengan caching.
3. **Fase 3 — Kontrol Tautan & QR Code**: Menambahkan toggle aktif/nonaktif, proteksi password (`/unlock/{code}`), dan generator QR Code SVG/PNG.
4. **Fase 4 — Mesin Analitik & Export CSV**: Membangun tabel `link_clicks`, `jobs.RecordClick` async, parser User-Agent/Referrer/UTM/IP Hash, dasbor analitik interaktif, dan streaming Export CSV.
5. **Fase 5 — REST API v1 & Manajemen API Token**: Membangun tabel `api_tokens`, stateless request guard `auth.Via`, seluruh endpoint `/api/v1`, serta halaman manajemen token di UI.
6. **Fase 6 — Scheduled Maintenance, Hardening & Pengujian Menyeluruh**: Menambahkan jadwal pembersihan, memperketat rate limit dan header keamanan, melengkapi seluruh feature test, serta verifikasi build akhir.
