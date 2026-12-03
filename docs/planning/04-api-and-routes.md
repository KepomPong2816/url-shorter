# 04 — Peta Routes, REST API v1 & Validasi Input

## 1. Peta Web Routes (`routes/web.go`)

Semua route web berjalan di dalam middleware group `web` (encrypted cookies, session, CSRF, `auth.Session[models.User]`, dan `inertia.Middleware`).

### 1.1 Public & Guest Shortener
| Method | Path | Name | Handler | Middleware | Respons |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/` | `home` | `welcome.Show` | - | `Inertia("Welcome")` + daftar tautan guest pada sesi saat ini |
| `POST` | `/shorten` | `guest.links.store` | `welcome.Store` | `ThrottlePerMinute(10)` | Validasi, simpan link guest (maks 30 hari), redirect back + flash link baru |
| `GET` | `/qr/{code}` | `guest.links.qr` | `linkqrcodes.PublicShow` | - | SVG/PNG QR Code untuk link tamu di sesi ini / link publik |

### 1.2 Autentikasi Web
| Method | Path | Name | Handler | Middleware | Respons |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/login` | `login` | `sessions.Create` | `RedirectIfAuthenticated` | `Inertia("Auth/Login")` |
| `POST` | `/login` | `login.store` | `sessions.Store` | `RedirectIfAuthenticated` | Verifikasi kredensial, klaim guest links, redirect intended `dashboard` |
| `GET` | `/register` | `register` | `registrations.Create` | `RedirectIfAuthenticated` | `Inertia("Auth/Register")` |
| `POST` | `/register` | `register.store` | `registrations.Store` | `RedirectIfAuthenticated`, `ThrottlePerMinute(5)` | Buat akun, login, klaim guest links, redirect `dashboard` |
| `POST` | `/logout` | `logout` | `sessions.Destroy` | `Authenticate` | Logout, `inertia.ClearHistory`, redirect `/` |

### 1.3 Dashboard, Manajemen Tautan & Pengaturan (Authenticated)
Seluruh group ini dilindungi oleh `auth.Authenticate{}`:

| Method | Path | Name | Handler | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/dashboard` | `dashboard` | `dashboard.Index` | Ringkasan KPI akun, grafik tren 7/30 hari, top 5 links |
| `GET` | `/links` | `links.index` | `links.Index` | Daftar tautan milik user + search + filter + paginasi |
| `POST` | `/links` | `links.store` | `links.Store` | Buat tautan pendek baru (custom alias, expiry, password opsional) |
| `GET` | `/links/{link}` | `links.show` | `links.Show` | Detail tautan & dasbor analitik (waktu, perangkat, asal trafik) |
| `PATCH` | `/links/{link}` | `links.update` | `links.Update` | Perbarui URL tujuan, custom alias, title, expiry, atau password |
| `DELETE` | `/links/{link}` | `links.destroy` | `links.Destroy` | Hapus tautan & invalidasi cache |
| `PATCH` | `/links/{link}/status` | `links.status.update` | `linkstatus.Update` | Toggle aktif/nonaktif tautan (`is_active`) |
| `GET` | `/links/{link}/qr` | `links.qr` | `linkqrcodes.Show` | Download / tampilkan QR Code (`?format=svg|png&size=256|512|1024`) |
| `GET` | `/links/{link}/export` | `links.export` | `linkexports.Show` | Download laporan analitik CSV (throttled `10/menit`, `100/hari`) |
| `GET` | `/settings/tokens` | `tokens.index` | `apitokens.Index` | Halaman manajemen API Token |
| `POST` | `/settings/tokens` | `tokens.store` | `apitokens.Store` | Buat API Token baru (tampilkan plaintext token sekali di flash) |
| `DELETE` | `/settings/tokens/{token}` | `tokens.destroy` | `apitokens.Destroy` | Cabut (*revoke*) API Token |

### 1.4 Password Unlock & Public Redirect
| Method | Path | Name | Handler | Middleware | Deskripsi |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/unlock/{code}` | `links.unlock` | `linkunlocks.Create` | - | Form input password untuk tautan terproteksi |
| `POST` | `/unlock/{code}` | `links.unlock.store` | `linkunlocks.Store` | `ThrottlePerMinute(10)` | Verifikasi password, simpan izin di session, catat klik, redirect `302` |
| `GET` | `/{code}` | `links.redirect` | `redirects.Show` | - | Redirect publik (`Where("code", routing.Matches("[a-zA-Z0-9-]+"))`) |

> **Catatan Spesifisitas Route:** Dalam Laravel for Go, route statis seperti `/login`, `/dashboard`, `/links`, `/unlock/{code}`, `/settings/tokens`, `/api/v1/...`, dan `/up` selalu lebih spesifik daripada `/{code}`. Route `/{code}` tetap harus didaftarkan dengan constraint `routing.Matches("[a-zA-Z0-9-]+")` dan validasi *reserved slugs* saat pembuatan alias.

---

## 2. Daftar Reserved Slugs

Daftar path berikut **dilarang** digunakan sebagai custom alias (`slug`):

`api`, `app`, `assets`, `auth`, `build`, `dashboard`, `docs`, `favicon.ico`, `health`, `home`, `link`, `links`, `login`, `logout`, `qr`, `register`, `robots.txt`, `settings`, `shorten`, `sitemap.xml`, `static`, `storage`, `tokens`, `unlock`, `up`, `verify`, `webhooks`.

---

## 3. Peta REST API v1 (`routes/api.go`, Prefix `/api/v1`)

Semua route API (kecuali `/api/v1/version` jika dipertahankan untuk health/info) menggunakan middleware `auth.Via(apitokens.User)` diikuti `middleware.ThrottlePerMinute(60)`.

| Method | Endpoint | Handler | Deskripsi |
| --- | --- | --- | --- |
| `GET` | `/api/v1/me` | `apitokens.Me` | Informasi user pemilik Bearer Token |
| `GET` | `/api/v1/links` | `apilinks.Index` | Daftar tautan terpaginasi (`?q=...&status=active|inactive|expired&page=1&per_page=15`) |
| `POST` | `/api/v1/links` | `apilinks.Store` | Membuat tautan pendek baru |
| `GET` | `/api/v1/links/{link}` | `apilinks.Show` | Detail satu tautan milik user (`404` jika milik user lain) |
| `PATCH` | `/api/v1/links/{link}` | `apilinks.Update` | Pembaruan parsial tautan |
| `DELETE` | `/api/v1/links/{link}` | `apilinks.Destroy` | Menghapus tautan (`204 No Content`) |
| `GET` | `/api/v1/links/{link}/stats` | `apilinkstats.Show` | Ringkasan & breakdown analitik (`?range=24h|7d|30d|90d|custom&from=...&to=...&exclude_bots=true`) |
| `GET` | `/api/v1/links/{link}/qr` | `linkqrcodes.APIShow` | Mengembalikan QR Code dalam format SVG (`image/svg+xml`) atau PNG (`image/png`) |

---

## 4. Kontrak Request & Response JSON

### 4.1 `POST /api/v1/links` — Request & Response (`201 Created`)
**Request:**
```json
{
  "original_url": "https://example.com/produk/sepatu-lari-2026?utm_source=ig",
  "slug": "promo-sepatu",
  "title": "Promo Sepatu Lari",
  "expires_at": "2026-12-31T23:59:59Z",
  "is_active": true,
  "password": null
}
```

**Response (`201 Created`):**
```json
{
  "data": {
    "id": 42,
    "slug": "promo-sepatu",
    "short_url": "http://localhost:8000/promo-sepatu",
    "original_url": "https://example.com/produk/sepatu-lari-2026?utm_source=ig",
    "title": "Promo Sepatu Lari",
    "is_custom_alias": true,
    "is_active": true,
    "has_password": false,
    "expires_at": "2026-12-31T23:59:59Z",
    "is_expired": false,
    "click_count": 0,
    "last_clicked_at": null,
    "qr_url": "http://localhost:8000/api/v1/links/42/qr",
    "created_at": "2026-12-03T06:20:00Z",
    "updated_at": "2026-12-03T06:20:00Z"
  }
}
```

### 4.2 `GET /api/v1/links/{link}/stats` — Response (`200 OK`)
```json
{
  "data": {
    "link": {
      "id": 42,
      "slug": "promo-sepatu",
      "short_url": "http://localhost:8000/promo-sepatu"
    },
    "filters": {
      "range": "7d",
      "from": "2026-11-26T00:00:00Z",
      "to": "2026-12-03T23:59:59Z",
      "exclude_bots": true
    },
    "summary": {
      "total_clicks": 1240,
      "unique_visitors": 890,
      "bot_clicks": 35
    },
    "timeline": [
      { "bucket": "2026-11-27", "clicks": 150, "unique_visitors": 112 },
      { "bucket": "2026-11-28", "clicks": 210, "unique_visitors": 160 }
    ],
    "devices": [
      { "device_type": "mobile", "clicks": 820 },
      { "device_type": "desktop", "clicks": 390 },
      { "device_type": "tablet", "clicks": 30 }
    ],
    "browsers": [
      { "name": "Chrome", "clicks": 710 },
      { "name": "Safari", "clicks": 340 }
    ],
    "operating_systems": [
      { "name": "Android", "clicks": 480 },
      { "name": "iOS", "clicks": 340 },
      { "name": "Windows", "clicks": 290 }
    ],
    "traffic_sources": [
      { "source": "social", "clicks": 620 },
      { "source": "direct", "clicks": 380 },
      { "source": "search", "clicks": 140 },
      { "source": "referral", "clicks": 100 }
    ],
    "top_referrers": [
      { "host": "l.instagram.com", "clicks": 490 },
      { "host": "google.com", "clicks": 130 }
    ],
    "utm_campaigns": [
      { "source": "ig", "medium": "story", "campaign": "ramadan", "clicks": 310 }
    ]
  }
}
```

### 4.3 Format Error Standar API
- `401 Unauthorized`: Token hilang, salah, atau kedaluwarsa.
- `404 Not Found`: Link tidak ditemukan atau bukan milik user terautentikasi.
- `422 Unprocessable Content`: Validasi gagal dengan struktur field error:
  ```json
  {
    "message": "The given data was invalid.",
    "errors": {
      "slug": ["Alias sudah digunakan oleh tautan lain."]
    }
  }
  ```
- `429 Too Many Requests`: Melebihi rate limit, disertai header `X-RateLimit-Limit`, `X-RateLimit-Remaining`, dan `Retry-After`.

---

## 5. Spesifikasi Validasi Input (`validation.For`)

### 5.1 `StoreLink` (Web & API)
- `OriginalURL` (`string`): `rule.Required`, `rule.Max(2048)`, `rule.URL`, `rules.SafeURL` (hanya `http`/`https`, bukan domain aplikasi sendiri).
- `Slug` (`*string`, transform lowercase & trim): `rule.Min(3)`, `rule.Max(64)`, `rule.Matches("^[a-z0-9]+(?:-[a-z0-9]+)*$")`, `rules.NotReservedSlug`, `model.Unique[models.Link]()` (pada kolom `slug`).
- `Title` (`*string`): `rule.Max(255)`.
- `ExpiresAt` (`*time.Time`): harus lebih besar dari `date.Now(ctx)` (minimal +1 menit); untuk *Guest*, wajib tidak melebihi `date.Now(ctx).Add(30 * 24 * time.Hour)`.
- `Password` (`*string`, hanya user login): jika diisi, `rule.Min(4)`, `rule.Max(72)`.

### 5.2 `UpdateLink` (PATCH Parsial dengan `validation.Sometimes[T]`)
Menggunakan `validation.Sometimes[T]` agar field yang tidak dikirim tetap mempertahankan nilai lama, sementara pengiriman `null` pada field opsional (`Title`, `ExpiresAt`, `Password`) berarti menghapus nilai tersebut:
- `OriginalURL`: `validation.Sometimes[string]` — jika ada, validasi sama dengan `StoreLink`.
- `Slug`: `validation.Sometimes[string]` — jika ada, validasi unik mengecualikan ID link saat ini (`model.Unique[models.Link]().Ignore(link.ID)`).
- `Title`: `validation.Sometimes[*string]`.
- `ExpiresAt`: `validation.Sometimes[*time.Time]`.
- `IsActive`: `validation.Sometimes[bool]`.
- `Password`: `validation.Sometimes[*string]` — jika `""` atau `null` hapus proteksi password (`password_hash = NULL`); jika diisi string baru, hash ulang dengan bcrypt.

### 5.3 `UnlockLink`
- `Password` (`string`): `rule.Required`, `rule.Max(72)`.

### 5.4 `StoreAPIToken`
- `Name` (`string`): `rule.Required`, `rule.Min(2)`, `rule.Max(100)`.
- `ExpiresInDays` (`*int`): opsional, jika diisi antara `1` s.d. `365`.

---

## 6. Spesifikasi Format Export CSV (`GET /links/{link}/export`)

- **Header HTTP**:
  - `Content-Type: text/csv; charset=utf-8`
  - `Content-Disposition: attachment; filename="analytics-{slug}-{YYYYMMDD}.csv"`
- **Kolom CSV**:
  1. `clicked_at_utc` (format RFC3339, mis. `2026-12-03T06:25:11Z`)
  2. `device_type`
  3. `browser`
  4. `os`
  5. `traffic_source`
  6. `referer_host`
  7. `utm_source`
  8. `utm_medium`
  9. `utm_campaign`
  10. `is_bot` (`true` / `false`)
  11. `visitor_hash` (12 karakter awal dari `ip_hash`)
- **Proteksi CSV Formula Injection**: Setiap sel teks yang diawali karakter `=`, `+`, `-`, `@`, `\t`, atau `\r` wajib diberi prefix apostrof `'` sebelum ditulis oleh `encoding/csv` agar aman saat dibuka di Excel atau Google Sheets.
- **Streaming**: Menggunakan `db.Cursor[models.LinkClick]` atau batch paging agar penggunaan memori tetap rendah walaupun jumlah klik mencapai puluhan ribu baris.
