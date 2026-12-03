# 05 — Rancangan Frontend UI/UX (Inertia v3 + React + Tailwind v4)

## 1. Arsitektur Frontend & Konvensi

Mengacu pada skill `inertia-frontend` dan konfigurasi `package.json`:
- **Inertia v3 (`@inertiajs/react ^3.8.0`)**:
  - Semua navigasi internal menggunakan `<Link>` agar transisi halaman cepat tanpa *full reload*.
  - Semua form menggunakan `<Form>` (atau `useForm` hanya jika membutuhkan kontrol programatik seperti *debounce search* atau form dinamis).
  - Pesan notifikasi (*toast/banner*) dibaca melalui `usePage().flash` (dari `inertia.Flash` di backend) dengan pengecekan tipe string yang aman.
- **TypeScript Strict (`tsconfig.json`)**:
  - Seluruh props halaman didefinisikan eksplisit pada tipe TypeScript yang sesuai dengan payload `inertia.Props` di Go.
  - Tipe bersama diletakkan di `resources/js/types/index.ts`; tipe khusus satu halaman diletakkan di file halaman terkait.
- **Tailwind CSS v4 (`resources/css/app.css`)**:
  - Memanfaatkan `@import "tailwindcss";` dan `@theme` token warna, tipografi, serta radius di `resources/css/app.css` tanpa `tailwind.config.js`.
  - Menggunakan `gap-*` untuk jarak antarelemen, serta mendukung tampilan responsif mobile & desktop.

### Rekomendasi Dependensi Frontend Minimal
- `lucide-react`: Ikon vektor yang ringan dan bersih untuk aksi copy, QR code, filter, perangkat, dan navigasi.
- `recharts`: Pustaka chart React yang deklaratif dan responsif untuk grafik *time-series* klik, distribusi perangkat, serta asal trafik (periksa kompatibilitas peer dependency React 19 saat instalasi, atau gunakan `chart.js` / SVG chart ringan bila diperlukan).

---

## 2. Struktur Direktori Frontend

```text
resources/js/
├── app.tsx                        # Entry point Inertia React
├── components/
│   ├── AnalyticsCharts.tsx        # Grafik Area/Line (Waktu), Bar/Pie (Perangkat & Trafik)
│   ├── CopyButton.tsx             # Tombol salin tautan pendek dengan feedback "Tersalin!"
│   ├── FlashToast.tsx             # Banner/toast notifikasi dari flash message
│   ├── LinkFormModal.tsx          # Modal/form buat & edit link (alias, expiry, password)
│   ├── Pagination.tsx             # Komponen paginasi Inertia
│   ├── QRCodeModal.tsx            # Pratinjau QR Code + tombol unduh SVG & PNG
│   ├── ShortenerHeroForm.tsx      # Form cepat pemendek URL di Landing Page
│   ├── StatsCard.tsx              # Kartu metrik KPI ringkas
│   └── StatusBadge.tsx            # Badge status (Aktif, Nonaktif, Kedaluwarsa, Terproteksi)
├── layouts/
│   ├── AppLayout.tsx              # Layout user login (Navbar/Sidebar: Dashboard, Links, API Tokens)
│   └── GuestLayout.tsx            # Layout landing page, auth, dan halaman unlock/status
├── pages/
│   ├── Auth/
│   │   ├── Login.tsx              # Form login + Remember me + link ke Register
│   │   └── Register.tsx           # Form registrasi akun baru
│   ├── Dashboard/
│   │   └── Index.tsx              # Ringkasan KPI akun, grafik tren, top 5 links
│   ├── Links/
│   │   ├── Expired.tsx            # Halaman publik tautan kedaluwarsa (410)
│   │   ├── Inactive.tsx           # Halaman publik tautan dinonaktifkan (410)
│   │   ├── Index.tsx              # Tabel manajemen seluruh link + search & filter
│   │   ├── Show.tsx               # Detail link + dasbor analitik lengkap + QR + Export CSV
│   │   └── Unlock.tsx             # Halaman input password untuk tautan terproteksi
│   ├── Tokens/
│   │   └── Index.tsx              # Manajemen API Token (buat, lihat sekali, revoke)
│   ├── Error.tsx                  # Halaman error kustom (404, 429, 500)
│   └── Welcome.tsx                # Landing page publik dengan quick shortener & guest history
└── types/
    └── index.ts                   # Shared props (AuthUser, LinkItem, AnalyticsData, Paginated)
```

---

## 3. Rancangan Setiap Halaman & Pengalaman Pengguna

### 3.1 Landing Page (`Welcome.tsx`)
- **Bagian Hero & Quick Shortener**:
  - Judul yang jelas, input URL panjang besar yang menonjol, opsi *collapsible* "Kustomisasi Alias & Masa Berlaku" (slug kustom + dropdown 1 hari / 7 hari / 30 hari).
  - Setelah submit, hasil tautan pendek langsung muncul pada kartu sorotan lengkap dengan tombol **Salin URL**, pratinjau **QR Code mini**, dan tombol unduh QR.
- **Riwayat Tautan Sesi (Guest)**:
  - Menampilkan daftar tautan yang dibuat pada sesi browser saat ini, dilengkapi banner ajakan (*CTA*): *"Daftar atau Masuk untuk menyimpan tautan permanen, mengatur proteksi password, dan melihat analitik lengkap."*

### 3.2 Halaman Autentikasi (`Auth/Login.tsx` & `Auth/Register.tsx`)
- Desain kartu bersih di tengah layar (`GuestLayout`), validasi error inline di bawah setiap input, checkbox *Remember Me* pada login, dan informasi bahwa tautan yang baru dibuat sebagai tamu akan otomatis terhubung ke akun setelah masuk.

### 3.3 Dasbor Ringkasan (`Dashboard/Index.tsx`)
- **4 Kartu KPI Utama**: Total Tautan, Tautan Aktif, Total Klik Seluruhnya, Klik 7 Hari Terakhir.
- **Quick Create Bar**: Input cepat di bagian atas dasbor agar pengguna login bisa langsung memendekkan URL tanpa berpindah halaman.
- **Grafik Tren Klik Akun**: Grafik area 7/30 hari terakhir.
- **Tabel Top 5 Tautan Terpopuler**: Menampilkan slug, URL tujuan, jumlah klik, dan tautan langsung ke halaman analitik masing-masing.

### 3.4 Manajemen Tautan (`Links/Index.tsx`)
- **Toolbar Pencarian & Filter**:
  - Input cari berdasarkan judul, alias/slug, atau URL asli.
  - Filter status: `Semua`, `Aktif`, `Nonaktif`, `Kedaluwarsa`, `Terproteksi Password`.
  - Tombol primer `+ Buat Tautan Baru` membuka `LinkFormModal`.
- **Daftar / Tabel Tautan**:
  - Kolom: Tautan Pendek (+ tombol copy instan), URL Asli (terpotong rapi dengan tooltip), Status (`StatusBadge`), Masa Berlaku, Total Klik, dan Aksi.
  - **Switch Toggle Aktif/Nonaktif** langsung di baris tabel (`PATCH /links/{link}/status`) tanpa harus membuka form edit.
  - Aksi cepat per baris: **Analitik**, **QR Code**, **Edit**, dan **Hapus** (dengan dialog konfirmasi).

### 3.5 Detail Tautan & Dasbor Analitik (`Links/Show.tsx`)
- **Header Ringkasan Tautan**:
  - Short URL besar dengan tombol Copy, URL tujuan asli, badge status (Aktif/Nonaktif/Expired/Password), toggle status, tombol Edit, dan tombol **Export CSV**.
- **Panel Kontrol Analitik**:
  - Pemilih rentang waktu: `24 Jam`, `7 Hari`, `30 Hari`, `90 Hari`, atau `Rentang Kustom (Dari – Sampai)`.
  - Checkbox/toggle `Sembunyikan Trafik Bot` (default aktif).
- **Grid Analitik**:
  1. **KPI Bar**: Total Klik (periode terpilih), Pengunjung Unik (*Unique Visitors*), Klik Bot terdeteksi, Klik Terakhir.
  2. **Grafik Performa Waktu (*Time-Series*)**: Area/Line chart membandingkan *Total Klik* vs *Unique Visitors* per jam (24h) atau per hari.
  3. **Panel Perangkat (*Devices, Browsers & OS*)**:
     - Donut/Bar chart kategori perangkat (`Desktop`, `Mobile`, `Tablet`, `Bot`).
     - Tabel peringkat *Top Browsers* dan *Top OS* dengan progress bar persentase.
  4. **Panel Asal Trafik (*Traffic Sources, Referrers & UTM*)**:
     - Chart/tabel distribusi saluran (`Direct`, `Social`, `Search`, `Referral`, `Email`, `UTM`).
     - Tabel *Top Referrer Hosts* (mis. `l.instagram.com`, `google.com`).
     - Tabel kampanye UTM (`utm_source` / `utm_medium` / `utm_campaign`).
- **Panel QR Code**:
  - Pratinjau QR Code langsung + tombol **Download SVG** dan **Download PNG** (pilihan ukuran 256/512/1024 px).

### 3.6 Halaman Publik Khusus (`Links/Unlock.tsx`, `Links/Expired.tsx`, `Links/Inactive.tsx`)
- **`Unlock.tsx`**: Menampilkan nama/slug tautan, ikon gembok, input password, pesan error jika password salah atau terkena *rate limit*, dan tombol "Lanjutkan ke Tautan".
- **`Expired.tsx` & `Inactive.tsx`**: Pesan ramah dan informatif bahwa tautan sudah melewati masa berlaku atau dinonaktifkan oleh pemiliknya, dengan tombol kembali ke beranda untuk membuat tautan baru.

### 3.7 Manajemen API Token (`Tokens/Index.tsx`)
- Form pembuatan token baru (Nama token + masa berlaku opsional).
- **Alert Sekali Tampil**: Segera setelah token dibuat, tampilkan token mentah lengkap dalam kotak salin khusus dengan peringatan *"Simpan token ini sekarang. Anda tidak akan dapat melihatnya lagi setelah halaman ini ditutup."*
- Tabel token aktif menampilkan nama, prefix (`lrv_xxxx...`), waktu terakhir digunakan, kedaluwarsa, dan tombol **Cabut Token (*Revoke*)**.
- Ringkasan contoh cepat pemakaian `curl` untuk endpoint `POST /api/v1/links` dan `GET /api/v1/links/{id}/stats`.
