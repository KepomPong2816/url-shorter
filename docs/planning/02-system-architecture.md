# 02 — Arsitektur Sistem

## 1. Gambaran Umum Arsitektur

Aplikasi dibangun sebagai monolith modular menggunakan **Laravel for Go (`go.laravel.com v0.1.1`)** di atas **Go 1.27.4**, dengan pemisahan tanggung jawab yang jelas antara *HTTP Handlers*, *Domain Actions*, *Models & Policies*, *Background Jobs*, dan *Inertia React Frontend*.

```mermaid
flowchart LR
    Browser["Browser (Inertia React + Vite)"] --> Router["Laravel for Go Router & Web Middleware"]
    APIClient["External API Client (Bearer Token)"] --> APIRouter["Router /api/v1 & auth.Via Guard"]

    Router --> WebHandlers["Web Handlers (handlers/)"]
    APIRouter --> APIHandlers["API Handlers (handlers/api*)"]

    WebHandlers --> Actions["Domain Actions (actions/)"]
    APIHandlers --> Actions
    WebHandlers --> RedirectHandler["Redirect Handler (handlers/redirects)"]

    Actions --> MySQL[("MySQL 8.x (InnoDB)")]
    Actions --> Cache[("Cache Store (Database / Redis)")]
    RedirectHandler --> Cache
    RedirectHandler --> MySQL
    RedirectHandler --> Queue[("Queue (Database / Redis)")]

    Queue --> Worker["Queue Worker (jobs.RecordClick)"]
    Worker --> MySQL
```

---

## 2. Adaptasi Starter Template ke MySQL & Go 1.27.4

Saat ini starter template pada repositori masih mengonfigurasi `postgres.Driver`. Berikut penyesuaian wajib saat masuk tahap implementasi:

### 2.1 `go.mod` & Versi Go
- Runtime target: **Go 1.27.4** (sudah terverifikasi di lingkungan lokal; `go.mod` menggunakan direktif `go 1.27`).
- Menambahkan paket eksternal terkurasi hanya untuk kapabilitas yang tidak tersedia di stdlib/framework, misalnya generator QR Code (`github.com/skip2/go-qrcode` atau pustaka QR Go murni yang mendukung PNG & SVG).

### 2.2 `bootstrap/app.go`
- Mengganti import `"go.laravel.com/db/postgres"` menjadi `"go.laravel.com/db/mysql"` dan mengisi `Drivers: []db.Driver{mysql.Driver}`.
- Mengatur `APIPrefix: "/api/v1"` pada `laravel.Routes`.
- Mengaktifkan `EncryptHistory: true` pada `inertia.Middleware` untuk menjaga keamanan halaman terautentikasi setelah logout.
- Mengirimkan shared props standar pada fungsi `share(r *web.Request)`:
  - `"name"`: `config.From(r).App.Name`
  - `"appUrl"`: `config.From(r).App.URL`
  - `"status"`: `r.Session().Get("status")`
  - `"auth"`: objek ringkas `models.CurrentUser(r)` (`id`, `name`, `email`) atau `nil` jika tamu.

### 2.3 Konfigurasi `.env` & `.env.example`
- Mengubah `DATABASE_URL` dari skema `postgres://` ke MySQL:
  ```ini
  DATABASE_URL=mysql://root:password@127.0.0.1:3306/url_shortener?parseTime=true&loc=UTC
  ```
- Catatan: Laravel for Go secara otomatis menangani presisi waktu mikrodetik (`DB_TIME_PRECISION=6` default) dan membaca `time.Time` dalam UTC.
- Konfigurasi `CACHE_STORE=database` dan `QUEUE_CONNECTION=database` untuk setup lokal tanpa ketergantungan eksternal tambahan, dengan kesiapan beralih ke `redis` di produksi hanya melalui `.env`.

---

## 3. Struktur Direktori Backend

Mengikuti konvensi `AGENTS.md` dan `writing-laravel-go-apps`, setiap resource memiliki paket handler yang ramping dan aksi domain bersama diletakkan di `actions/`:

```text
url-shortener/
├── actions/
│   ├── analytics.go          # Parsing UA/Referer/UTM, IP hash, query agregasi, streaming CSV
│   ├── apitokens.go          # Pembuatan token acak, SHA-256 hash, dan validasi prefix
│   ├── links.go              # Pembuatan link, slug generator, klaim guest link, cache invalidation
│   └── qrcodes.go            # Render QR Code PNG/SVG dari short URL
├── bootstrap/
│   └── app.go                # Konfigurasi driver MySQL, middleware, Inertia share, APIPrefix
├── commands/
│   ├── commands.go           # Registrasi seluruh console commands (commands.All)
│   ├── prune_expired_links.go# Pembersihan tautan tamu yang kedaluwarsa lama
│   └── schedule.go           # Jadwal tugas harian/per jam
├── database/
│   ├── factories/            # User, Link, LinkClick, APIToken factories untuk testing
│   ├── migrations/           # Migrasi MySQL forward-only (1 tabel per file)
│   └── seeders/              # Seeder data demo untuk pengembangan lokal
├── handlers/
│   ├── apilinks/             # REST API v1 CRUD links (Index, Store, Show, Update, Destroy)
│   ├── apilinkstats/         # REST API v1 statistik & QR (Show stats, QR endpoint)
│   ├── apitokens/            # Guard stateless (User) + Web handler CRUD token (Index, Store, Destroy)
│   ├── dashboard/            # Ringkasan KPI & top links (Index)
│   ├── linkexports/          # Download CSV laporan analitik (Show)
│   ├── linkqrcodes/          # Unduh/preview QR Code SVG & PNG (Show)
│   ├── links/                # Manajemen link terautentikasi (Index, Store, Show, Update, Destroy)
│   ├── linkstatus/           # Sub-resource toggle aktif/nonaktif (Store/Destroy atau Update)
│   ├── linkunlocks/          # Form & verifikasi password tautan terproteksi (Create, Store)
│   ├── redirects/            # Handler publik GET /{code} (Show)
│   ├── registrations/        # Registrasi user baru + klaim guest links (Create, Store)
│   ├── sessions/             # Login & Logout + klaim guest links (Create, Store, Destroy)
│   └── welcome/              # Landing page & pemendekan URL untuk tamu (Show, Store)
├── jobs/
│   ├── jobs.go               # Registrasi jobs.All
│   └── record_click.go       # Job asinkron pencatatan LinkClick & increment click_count
├── models/
│   ├── api_token.go          # Model APIToken & policy DeleteAPIToken
│   ├── link.go               # Model Link & policy ViewLink, UpdateLink, DeleteLink
│   ├── link_click.go         # Model LinkClick & konstanta DeviceType/TrafficSource
│   └── user.go               # Model User & CurrentUser(ctx)
├── routes/
│   ├── api.go                # Definisi route /api/v1
│   └── web.go                # Definisi route web & public redirect /{code}
├── rules/
│   ├── reserved_slug.go      # Validasi daftar slug terlarang
│   └── safe_url.go           # Validasi skema http/https & pencegahan redirect loop
└── tests/
    └── feature/              # Feature & job tests dengan RefreshDatabase
```

---

## 4. Diagram Sequence Alur Kritis

### 4.1 Hot-Path Redirect & Async Analytics (`GET /{code}`)

```mermaid
sequenceDiagram
    participant V as "Visitor Browser"
    participant R as "redirects.Show"
    participant C as "Cache Store"
    participant DB as "MySQL 8.x"
    participant Q as "Queue (jobs.RecordClick)"

    V->>R: GET /{code}
    R->>C: Get("link:slug:{code}")
    alt Cache Miss
        C-->>R: Not Found
        R->>DB: SELECT link WHERE slug = ?
        alt Link Tidak Ada
            DB-->>R: NotFoundError
            R-->>V: 404 Not Found
        else Link Ada
            DB-->>R: CachedLinkPayload
            R->>C: Put("link:slug:{code}", payload, TTL)
        end
    else Cache Hit
        C-->>R: CachedLinkPayload
    end

    alt !is_active
        R-->>V: 410 Inertia("Links/Inactive")
    else expires_at <= date.Now(ctx)
        R-->>V: 410 Inertia("Links/Expired")
    else password_hash != "" dan belum unlock di session
        R-->>V: 302 Redirect /unlock/{code}
    else Siap Redirect
        R->>Q: Dispatch(jobs.RecordClick{LinkID, ClickedAt, IP, UA, Referer, QueryUTM})
        R-->>V: 302 Found -> Location: original_url
    end

    Q->>DB: INSERT INTO link_clicks (...)
    Q->>DB: UPDATE links SET click_count = click_count + 1, last_clicked_at = ? WHERE id = ?
```

### 4.2 Alur Tautan Terproteksi Password (`/unlock/{code}`)

```mermaid
sequenceDiagram
    participant V as "Visitor Browser"
    participant U as "linkunlocks Handler"
    participant DB as "MySQL 8.x"
    participant S as "Session Store"
    participant Q as "Queue"

    V->>U: GET /unlock/{code}
    U->>DB: Cari link by slug (pastikan aktif & belum expired)
    U-->>V: 200 Inertia("Links/Unlock", {slug, title})

    V->>U: POST /unlock/{code} {password}
    U->>U: Cek ThrottlePerMinute (anti brute-force)
    U->>DB: Verifikasi bcrypt.CompareHashAndPassword
    alt Password Salah
        U-->>V: 422 Validation Error pada field password
    else Password Benar
        U->>S: Simpan unlocked_link_ids[link.ID] = password_version_hash
        U->>Q: Dispatch(jobs.RecordClick)
        U-->>V: 302 Found -> original_url
    end
```

### 4.3 Alur REST API v1 dengan Bearer Token

```mermaid
sequenceDiagram
    participant C as "API Client"
    participant G as "auth.Via(apitokens.User)"
    participant T as "ThrottlePerMinute(60)"
    participant H as "apilinks / apilinkstats"
    participant DB as "MySQL 8.x"

    C->>G: GET /api/v1/links (Authorization: Bearer lrv_...)
    G->>G: SHA-256 hash token dari header
    G->>DB: SELECT api_tokens JOIN users WHERE token_hash = ? AND (expires_at IS NULL OR expires_at > NOW)
    alt Token Invalid / Expired
        G-->>C: 401 Unauthorized JSON
    else Token Valid
        G->>DB: Update last_used_at (ringan / throttled per menit)
        G->>T: Lanjut cek rate limit berdasarkan User ID
        T->>H: Jalankan handler
        H->>DB: Query / Mutasi milik user.ID + auth.Authorize
        H-->>C: 200 / 201 / 404 / 422 JSON Response
    end
```

---

## 5. Strategi Caching & Invalidasi

1. **Key Format**: `link:slug:{lowercase_slug}` menyimpan struct ringan `CachedLink` (`ID`, `Slug`, `OriginalURL`, `IsActive`, `ExpiresAt`, `HasPassword`, `PasswordDigestPrefix`).
2. **TTL Adaptif**: Default `10 * time.Minute`. Jika `ExpiresAt != nil` dan sisa waktunya kurang dari 10 menit, gunakan sisa waktu tersebut sebagai TTL; jika sudah kedaluwarsa, jangan disimpan lama ke cache.
3. **Invalidasi Eksplisit**: Setiap operasi mutasi pada `Link` (edit URL, ganti alias/slug, ubah masa berlaku, toggle `is_active`, ubah/hapus password, atau hapus link) wajib memanggil `actions.InvalidateLinkCache(ctx, oldSlug, newSlug)` yang menjalankan `cache.Forget`.
4. **Negative Caching**: Tidak men-cache *miss* (`404`) secara permanen agar ketika slug baru dibuat, link tersebut langsung aktif seketika.

---

## 6. Strategi Mesin Analitik (`actions/analytics.go`)

Saat `jobs.RecordClick` dieksekusi oleh *queue worker*:

1. **Privacy-Safe IP Hashing**:
   - Ambil IP klien dari request (`r.IP()`).
   - Hitung `ip_hash = hex(sha256(appKey + ":" + linkID + ":" + ip))` atau salt harian/global dari konfigurasi aplikasi.
   - Raw IP tidak pernah disimpan ke tabel `link_clicks` atau log.
2. **Parsing User-Agent (`device_type`, `browser`, `os`, `is_bot`)**:
   - Deteksi pola bot umum terlebih dahulu (`bot`, `crawler`, `spider`, `slurp`, `curl`, `wget`, `python-requests`, `headless`, `whatsapp`, `telegrambot`, `facebookexternalhit`, `twitterbot`, `slackbot`). Jika cocok, set `is_bot = true` dan `device_type = "bot"`.
   - Klasifikasikan perangkat: `mobile`, `tablet`, `desktop`, atau `unknown`.
   - Ekstrak nama browser utama (`Chrome`, `Safari`, `Firefox`, `Edge`, `Opera`, `Samsung Internet`, `Other`) dan OS (`Windows`, `macOS`, `iOS`, `Android`, `Linux`, `ChromeOS`, `Other`).
3. **Klasifikasi Asal Trafik (`traffic_source`, `referer_host`, UTM)**:
   - Ekstrak `utm_source`, `utm_medium`, `utm_campaign` dari query string URL yang diakses (jika ada) dan potong maksimal 100 karakter.
   - Parse header `Referer` untuk mendapatkan `referer_host` (tanpa query string sensitif untuk tampilan ringkas; simpan `referer_url` yang sudah dipotong aman maksimal 500 karakter jika diperlukan).
   - Aturan klasifikasi `traffic_source`:
     - Jika `utm_source` atau `utm_medium` terisi → `"utm"` (atau tetap catat kategori saluran dari `utm_medium` jika relevan, namun konsisten menyediakan kolom `traffic_source` dan kolom `utm_*` terpisah).
     - Jika `referer_host` kosong → `"direct"`.
     - Jika `referer_host` cocok dengan mesin pencari (`google.*`, `bing.com`, `duckduckgo.com`, `yahoo.com`, `baidu.com`, `yandex.*`) → `"search"`.
     - Jika `referer_host` cocok dengan media sosial (`t.co`, `twitter.com`, `x.com`, `facebook.com`, `l.facebook.com`, `instagram.com`, `l.instagram.com`, `linkedin.com`, `lnkd.in`, `tiktok.com`, `youtube.com`, `reddit.com`, `threads.net`, `wa.me`) → `"social"`.
     - Jika cocok dengan layanan webmail (`mail.google.com`, `outlook.live.com`, `mail.yahoo.com`) → `"email"`.
     - Selain itu → `"referral"`.

---

## 7. Desain Keamanan & Rate Limiting

| Endpoint / Aksi | Kebijakan Keamanan & Rate Limit |
| --- | --- |
| `POST /login` & `POST /register` | Rate limit 5 percobaan gagal per menit per IP+email (`rate.Hit` hanya saat gagal). |
| `POST /shorten` (Guest) | `middleware.ThrottlePerMinute(10)` per IP dengan bucket `"guest-shorten"` + validasi URL ketat & masa berlaku maks 30 hari. |
| `POST /unlock/{code}` | `middleware.ThrottlePerMinute(10)` dengan bucket `"unlock-link"` agar password link tidak bisa di-brute-force. |
| `GET /links/{link}/export` | `middleware.ThrottlePerMinute(10).WithLimits(rate.PerDay(100))` + verifikasi policy `ViewLink`. |
| `/api/v1/*` | Guard stateless `auth.Via(apitokens.User)` lalu `middleware.ThrottlePerMinute(60)` per User ID. |
| Isolasi Multi-Tenant | Semua akses ke `/links/{link}` dan `/api/v1/links/{link}` yang bukan milik `CurrentUser` mengembalikan `404` (bukan `403`) agar ID/eksistensi tautan pengguna lain tidak bocor. |
| Pencegahan Redirect Loop & XSS | Menolak skema non-`http`/`https`, menolak hostname yang sama dengan `APP_URL`, dan menolak kredensial tertanam pada URL jika mencurigakan. |
