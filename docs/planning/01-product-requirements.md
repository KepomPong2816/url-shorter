# 01 — Product Requirements Document (PRD)

## 1. Visi & Tujuan Produk

### 1.1 Latar Belakang
URL modern—terutama yang menyertakan parameter pelacakan kampanye (UTM), ID panjang, atau query string kompleks—sering kali sulit dibaca, mudah terpotong saat dibagikan di media sosial atau pesan instan, serta tidak memberikan visibilitas mengenai seberapa efektif tautan tersebut diklik.

### 1.2 Tujuan Produk
Membangun aplikasi web **URL Shortener** yang:
- Mengubah URL panjang menjadi tautan pendek yang bersih, andal, dan mudah diingat dalam hitungan milidetik.
- Memberikan kendali penuh kepada pemilik tautan melalui alias kustom, batas masa berlaku, status aktif/nonaktif, serta proteksi password.
- Menyediakan dasbor analitik yang jelas dan dapat diekspor untuk memahami tren klik berdasarkan **waktu**, **perangkat**, dan **asal trafik**.
- Menyediakan **QR Code** otomatis dan **REST API v1** untuk mendukung distribusi omnichannel maupun otomatisasi sistem eksternal.

---

## 2. Persona & Model Akses Hybrid

| Aspek | Tamu (*Guest*) | Pengguna Terdaftar (*Authenticated User*) | Klien API (*API Client*) |
| --- | --- | --- | --- |
| **Autentikasi** | Tanpa login (dilacak via session token sementara) | Email & Password (Session Cookie + Remember Me) | Bearer Token (`Authorization: Bearer ...`) |
| **Buat Tautan Pendek** | Ya (via landing page) | Ya (via Dashboard / halaman Links) | Ya (`POST /api/v1/links`) |
| **Custom Alias** | Ya (opsional, selama tersedia) | Ya (bebas selama tidak duplikat/reserved) | Ya |
| **Masa Berlaku Tautan** | Wajib dibatasi (default 7 hari, maks 30 hari) | Fleksibel (custom tanggal/jam atau permanen) | Fleksibel |
| **Edit / Hapus / Toggle Aktif** | Tidak (kecuali setelah klaim akun) | Ya (hanya tautan miliknya) | Ya (hanya tautan miliknya) |
| **Proteksi Password Tautan** | Tidak | Ya | Ya |
| **QR Code Otomatis** | Pratinjau & unduh langsung setelah membuat | Pratinjau & unduh SVG/PNG kapan saja | Endpoint `GET /api/v1/links/{link}/qr` |
| **Dasbor Analitik & Export CSV** | Tidak (hanya tampil jumlah klik ringkas di riwayat sesi jika ada) | Ya (grafik lengkap, filter periode & bot, Export CSV) | Ya (`GET /api/v1/links/{link}/stats`) |
| **Manajemen API Token** | Tidak | Ya (buat, lihat prefix, cabut token) | Menggunakan token yang dibuat dari UI |
| **Rate Limit** | Ketat (per IP, mis. 10 link/menit) | Moderat (per User ID, mis. 60 req/menit) | Terkontrol per User/Token (mis. 60 req/menit) |

---

## 3. Kebutuhan Fungsional (Functional Requirements)

### FR-01: Pemendekan URL Dasar
- Pengguna memasukkan URL tujuan pada form pemendekan.
- Sistem memvalidasi bahwa URL tujuan memiliki format valid, skema `http` atau `https`, panjang maksimal 2.048 karakter, dan **bukan** URL yang mengarah balik ke domain aplikasi sendiri (*redirect loop prevention*) maupun skema berbahaya (`javascript:`, `data:`, `vbscript:`, `file:`).
- Jika pengguna tidak mengisi alias kustom, sistem menghasilkan slug acak 7 karakter alfanumerik menggunakan karakter yang tidak membingungkan secara visual (menghindari `0`, `O`, `o`, `1`, `l`, `I`), dengan mekanisme *retry* otomatis jika terjadi tabrakan.
- Sistem menyimpan tautan dan menampilkan hasil tautan pendek lengkap, tombol salin sekali klik (*one-click copy*), serta QR Code instan.

### FR-02: Kustomisasi Alias (*Custom Slug*)
- Pengguna dapat menentukan alias kustom sesuai keinginan (misalnya `promo-ramadan-2026`).
- Aturan slug:
  - Panjang minimal 3 karakter dan maksimal 64 karakter.
  - Hanya mengizinkan huruf kecil, angka, dan tanda hubung (`^[a-z0-9-]+$`), tidak diawali atau diakhiri dengan `-`, serta tanpa `--` berurutan.
  - Input otomatis dinormalisasi ke huruf kecil (*lowercase*) dan di-trim sebelum validasi keunikan.
  - Dilarang menggunakan daftar *reserved slugs* (seperti `login`, `register`, `dashboard`, `links`, `api`, `unlock`, `up`, `assets`, dll.).
- Jika alias sudah dipakai atau termasuk *reserved slug*, sistem mengembalikan pesan validasi yang jelas pada field `slug`.

### FR-03: Pengaturan Masa Berlaku Tautan (*Link Expiration*)
- Pengguna dapat menentukan `expires_at` (tanggal dan waktu kedaluwarsa dalam UTC; ditampilkan di UI sesuai zona waktu lokal pengguna).
- Untuk **Guest**, tautan otomatis kedaluwarsa maksimal 30 hari dari waktu pembuatan (default 7 hari jika tidak dipilih).
- Untuk **Authenticated User**, `expires_at` bersifat opsional (`null` berarti aktif selamanya).
- Evaluasi kedaluwarsa di backend wajib menggunakan `date.Now(ctx)` agar konsisten dengan zona waktu UTC dan dapat diuji dengan simulasi waktu.
- Saat pengunjung mengakses tautan pendek yang sudah melewati `expires_at`, sistem **tidak** melakukan redirect, melainkan menampilkan halaman status kedaluwarsa (`410 Gone` / halaman Inertia `Links/Expired`).

### FR-04: Layanan Redirect Cepat (`GET /{code}`)
- Pengunjung yang mengakses `/{code}` akan dialihkan ke `original_url` menggunakan HTTP **`302 Found`** (dipilih dibanding `301` agar browser tidak men-cache redirect secara permanen sehingga pencatatan klik, perubahan URL tujuan, penonaktifan link, dan kedaluwarsa tetap akurat).
- Header respons menambahkan `Cache-Control: no-store, private` atau `no-cache` untuk menjaga akurasi analitik.
- Urutan pemeriksaan saat redirect:
  1. Cek eksistensi slug (dari cache lalu fallback ke MySQL). Jika tidak ditemukan → `404 Not Found`.
  2. Cek status aktif (`is_active == true`). Jika nonaktif → tampilkan halaman `Links/Inactive` (`410 Gone` atau `403/410` sesuai kebijakan konsisten — direkomendasikan `410 Gone` agar mesin pencari/klien paham tautan tidak tersedia).
  3. Cek masa berlaku (`expires_at != nil && !expires_at.After(date.Now(ctx))`). Jika kedaluwarsa → tampilkan halaman `Links/Expired` (`410 Gone`).
  4. Cek proteksi password (`password_hash != nil`). Jika terproteksi dan session visitor belum memiliki izin akses untuk link tersebut → redirect ke `GET /unlock/{code}`.
  5. Dispatch job asinkron `jobs.RecordClick` untuk mencatat analitik tanpa memblokir respons redirect, lalu kirim `302 Found` ke `original_url`.

### FR-05: Toggle Aktif/Nonaktif & Proteksi Password Tautan
- **Toggle Aktif/Nonaktif**: Pemilik tautan dapat menonaktifkan atau mengaktifkan kembali tautan kapan saja melalui tombol toggle di daftar tautan maupun halaman detail. Tautan nonaktif tidak dapat diakses publik namun tetap menyimpan seluruh riwayat analitiknya.
- **Proteksi Password**:
  - Pemilik dapat menyetel, mengganti, atau menghapus password pada tautan miliknya.
  - Password disimpan sebagai hash `bcrypt` (`password_hash`) dan tidak pernah dikirim ke frontend/API JSON.
  - Pengunjung yang mengakses tautan terproteksi diarahkan ke halaman `/unlock/{code}` untuk memasukkan password.
  - Jika password benar, sistem menyimpan status terverifikasi di session visitor untuk `link.ID` tersebut (berlaku selama sesi atau hingga password link diubah) lalu mengarahkan ke `original_url` sambil mencatat klik.
  - Percobaan password salah pada `/unlock/{code}` dibatasi dengan *rate limit* untuk mencegah *brute force*.

### FR-06: QR Code Otomatis
- Setiap tautan yang dibuat langsung memiliki QR Code yang mengarah ke URL pendek (`{APP_URL}/{slug}`).
- Pengguna dapat melihat pratinjau QR Code dalam modal atau panel detail tautan, serta mengunduhnya dalam format **SVG** (vektor tajam untuk cetak) maupun **PNG** (siap pakai untuk media sosial/presentasi) dengan pilihan ukuran (mis. `256px`, `512px`, `1024px`).

### FR-07: Dasbor Analitik Performa Klik
Dasbor analitik tersedia di dua level:
1. **Ringkasan Akun (`/dashboard`)**: Total tautan, total tautan aktif, total klik keseluruhan, klik 7 hari terakhir, grafik tren klik agregat akun, dan daftar 5 tautan dengan performa tertinggi.
2. **Analitik Per Tautan (`/links/{link}`)**:
   - **Metrik Ringkas (KPI)**: Total klik, estimasi pengunjung unik (*unique visitors* berdasarkan `ip_hash`), klik hari ini, dan tanggal klik terakhir.
   - **Filter**: Rentang waktu (`24h`, `7d`, `30d`, `90d`, atau rentang tanggal `from`–`to`) serta opsi *toggle* `Exclude Bots` (aktif secara default agar metrik manusia tetap bersih).
   - **Berdasarkan Waktu**: Grafik *time-series* (per jam untuk rentang `24h`, per hari untuk rentang lainnya) yang menampilkan total klik dan unique clicks.
   - **Berdasarkan Perangkat**: Distribusi kategori perangkat (`Desktop`, `Mobile`, `Tablet`, `Bot`, `Unknown`), daftar *Top Browsers*, dan daftar *Top Operating Systems*.
   - **Berdasarkan Asal Trafik**: Distribusi kategori saluran (`Direct`, `Search`, `Social`, `Email`, `Referral`, `UTM Campaign`), daftar *Top Referrer Hosts*, dan ringkasan parameter `utm_source` / `utm_medium` / `utm_campaign`.

### FR-08: Export Laporan Analitik ke CSV
- Pemilik tautan dapat mengunduh data log klik mentah (yang telah dianonimkan) dalam format `.csv` dari halaman detail tautan.
- Export menghormati filter yang sedang aktif (`from`, `to`, `exclude_bots`).
- Kolom CSV mencakup: `clicked_at_utc`, `device_type`, `browser`, `os`, `traffic_source`, `referer_host`, `utm_source`, `utm_medium`, `utm_campaign`, `is_bot`, `visitor_hash_prefix`.
- Seluruh nilai string disanitasi terhadap *CSV Formula Injection* sebelum ditulis ke output.

### FR-09: Manajemen Akun & Klaim Tautan Tamu
- Pengguna dapat mendaftar akun baru (`/register`), masuk (`/login`) dengan opsi *Remember Me*, dan keluar (`/logout`).
- Saat pengguna mendaftar atau login dari sesi browser yang sebelumnya membuat tautan sebagai *Guest*, sistem secara otomatis mengaitkan tautan-tautan tamu tersebut (`guest_token` di session) ke `user_id` akun yang baru masuk.

### FR-10: REST API v1 & Manajemen API Token
- Pengguna terdaftar dapat membuat API Token baru dengan nama deskriptif (mis. `"Zapier Integration"`, `"CLI Script"`) dan masa berlaku opsional.
- Nilai token mentah (*plaintext*) hanya ditampilkan **satu kali** tepat setelah token dibuat; sistem hanya menyimpan `SHA-256` hash-nya di database beserta beberapa karakter prefix untuk identifikasi.
- Pengguna dapat melihat daftar token (beserta waktu terakhir digunakan `last_used_at`) dan mencabut (*revoke*) token kapan saja.
- Klien eksternal dapat mengakses endpoint `/api/v1/links` (CRUD) dan `/api/v1/links/{link}/stats` serta `/api/v1/links/{link}/qr`.

---

## 4. Kebutuhan Non-Fungsional (Non-Functional Requirements)

| Kategori | Target & Standar |
| --- | --- |
| **Performa Redirect** | Target latensi p95 `< 50 ms` pada cache hit; pencatatan analitik berjalan asinkron melalui queue worker agar tidak menambah latensi ke pengunjung. |
| **Skalabilitas Database** | Desain skema MySQL 8.x (`InnoDB`) dengan *composite index* pada `(link_id, clicked_at)` dan kolom counter denormalisasi `click_count` untuk daftar cepat. |
| **Keamanan Aplikasi** | Proteksi CSRF pada semua form web, hashing password `bcrypt`, API token di-hash `SHA-256`, proteksi *rate limiting* di endpoint sensitif, serta isolasi multi-tenant (mengembalikan `404` saat user mengakses link milik user lain agar tidak membocorkan eksistensi data). |
| **Keamanan Redirect** | Validasi URL ketat (hanya `http`/`https`, cegah loopback/self-domain redirect), tidak melakukan eksekusi konten dari URL target. |
| **Privasi Data Pengunjung** | Alamat IP pengunjung **tidak pernah disimpan mentah**; di-hash menggunakan `SHA-256` dengan *salt* aplikasi sehingga tetap dapat menghitung unique visitors tanpa menyimpan PII (*Personally Identifiable Information*). |
| **Kompatibilitas UI** | Antarmuka responsif (*mobile-first* & *desktop*), mendukung *keyboard navigation*, kontras aksesibel, dan penanganan loading/error state yang jelas melalui Inertia v3. |

---

## 5. Alur Pengguna Utama

### 5.1 Alur Pemendekan URL (Guest & Klaim Akun)

```mermaid
flowchart TD
    A["Pengunjung buka Landing Page (/)"] --> B["Input URL panjang & alias opsional"]
    B --> C{"Validasi URL & Slug?"}
    C -- "Gagal" --> D["Tampilkan error validasi pada form"]
    C -- "Lolos" --> E["Simpan Link dengan guest_token & masa berlaku maks 30 hari"]
    E --> F["Tampilkan Short URL, Tombol Copy & QR Code"]
    F --> G{"Pengguna daftar atau login?"}
    G -- "Tidak" --> H["Riwayat link tetap tampil di sesi browser saat ini"]
    G -- "Ya" --> I["Klaim link dengan guest_token ke user_id"]
    I --> J["Akses penuh Manajemen Link, Analitik & Export CSV"]
```

### 5.2 Alur Pengunjung Mengakses Tautan Pendek (`GET /{code}`)

```mermaid
flowchart TD
    A["Request GET /{code}"] --> B{"Cek Cache / MySQL by slug"}
    B -- "Tidak ditemukan" --> C["404 Not Found"]
    B -- "Ditemukan" --> D{"Link aktif (is_active)?"}
    D -- "Tidak" --> E["Tampilkan halaman Links/Inactive (410)"]
    D -- "Ya" --> F{"Sudah melewati expires_at?"}
    F -- "Ya" --> G["Tampilkan halaman Links/Expired (410)"]
    F -- "Tidak" --> H{"Memiliki password_hash?"}
    H -- "Ya" --> I{"Session sudah terverifikasi untuk link ini?"}
    I -- "Belum" --> J["Redirect ke GET /unlock/{code}"]
    J --> K["Visitor submit password di POST /unlock/{code}"]
    K -- "Salah" --> L["Tampilkan error & hitung rate limit"]
    K -- "Benar" --> M["Simpan izin di session"]
    M --> N["Dispatch jobs.RecordClick ke Queue"]
    I -- "Sudah" --> N
    H -- "Tidak" --> N
    N --> O["HTTP 302 Found ke original_url"]
```
