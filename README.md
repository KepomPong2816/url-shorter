# Shortify — URL Shortener & QR Code Platform

Shortify is a full-stack URL shortener, branded link manager, QR code generator, and analytics platform built with **Go 1.27**, **Laravel for Go**, **Inertia v3 + React 19 + TypeScript**, **Tailwind CSS v4**, and **MariaDB**.

---

## Key Features

- **URL Shortening & Instant QR Codes**: Guest & authenticated shortening, custom aliases, expiration dates (404 non-scrollable page), password-protected links (`/unlock/{code}`), toggle active/inactive (`410 Gone`), and SVG/PNG QR downloads.
- **Email Activation (Mailtrap)**: Built-in signed email verification flow backed by Mailtrap API (`MAIL_MAILER=mailtrap`).
- **Link Organization & Bulk Import**: Campaigns/folders, color tags, and bulk CSV import (`/links/bulk`) up to 200 rows.
- **Analytics, Geolocation & Export**: Async click ingestion (`jobs.RecordClick`), device/browser/OS/UTM/referrer charts, country & city geolocation (`link_clicks`), bot filtering, and formula-injection-safe CSV export.
- **Smart Redirect & A/B Split Testing**: Priority-ordered iOS/Android/Desktop/Tablet/Mobile rules plus deterministic SHA-256 sticky weighted A/B split testing (`link_targets`).
- **Metadata Auto-Fetch, Click Quotas & URL Safety**: Async HTML `<title>` / `og:title` fetching (`FetchLinkMetadata`), atomic `max_clicks` quotas (`410 Gone`), and SSRF/private-IP/obfuscated-IP/blocked-domain URL validation (`rules.CheckURLSafety`).
- **Custom Domains (Branded Links)**: Connect custom domains (`/settings/domains`), verify via DNS TXT (`_shortify.<domain>`) or CNAME, and serve host-isolated short URLs.
- **REST API v1 & Signed Webhooks**: Bearer token authentication (`/api/v1/...`), hourly daily stats aggregation (`link_daily_stats`), and HMAC-SHA256 signed webhooks (`link.created`, `link.clicked`, `link.limit_reached`) with delivery logs.
- **Admin Visitor Logs & Dark/Light Mode**: Role-gated `/visitors` country analytics dashboard and persistent Dark/Light theme support.

---

## Prerequisites

- **Go** `1.27+`
- **Node.js** `^22.18.0 || ^24.11.0 || >=26.0.0` (note: system Vite/Rolldown tooling requires Node 22+ or 24+)
- **MariaDB / MySQL** (local database `url-shorter` on `127.0.0.1:3306`)
- **Redis** (optional for local dev; recommended for production cache, queue, and sessions)

---

## Local Setup

1. **Configure `.env`**:
   Copy `.env.example` to `.env` if needed and verify database & mail values:
   ```env
   APP_URL=http://localhost:8000
   DATABASE_URL=mariadb://root@127.0.0.1:3306/url-shorter?parseTime=true&loc=UTC

   MAIL_MAILER=mailtrap
   MAILTRAP_API_TOKEN=<your-mailtrap-api-token>
   MAIL_FROM_ADDRESS=hello@demomailtrap.co

   AUTO_FETCH_METADATA=true
   BLOCK_PRIVATE_IPS=true
   BLOCKED_URL_DOMAINS=
   CUSTOM_DOMAIN_CNAME_TARGET=
   ```
   > For local offline testing without a Mailtrap token, set `MAIL_MAILER=log`.

2. **Install Frontend Dependencies & Build**:
   ```bash
   npm install
   npm run types:check
   npm run build
   ```

3. **Run Migrations & Demo Seeder**:
   ```bash
   go run . migrate
   go run . db:seed demo
   ```
   Demo admin account created by `demo`:
   - Email: `demo@shortify.test`
   - Password: `password`

4. **Start Development Servers** (App + Queue Worker + Vite):
   ```bash
   npm run dev
   ```
   Or start processes individually:
   ```bash
   go run . serve
   go run . queue:work
   go run . schedule:work
   ```

---

## Useful Commands

| Command | Purpose |
| :--- | :--- |
| `go test -v ./...` | Run the full backend feature & mail test suite (SQLite in-memory/file) |
| `go vet ./...` | Run Go static analysis |
| `npm run types:check` | Typecheck TypeScript frontend (`tsc --noEmit`) |
| `npm run build` | Build production Vite + Inertia React assets |
| `go run . migrate` | Apply pending database migrations |
| `go run . analytics:aggregate-daily --days=2` | Aggregate click stats into `link_daily_stats` |
| `go run . links:prune-expired --days=30` | Prune expired links older than 30 days |
| `go run . system:status` | Verify active cache/queue/session stores and cache roundtrip |

See [docs/production-scalability.md](docs/production-scalability.md) for Redis failover, horizontal workers, custom domain reverse-proxy setup, and Webhook HMAC verification details.
