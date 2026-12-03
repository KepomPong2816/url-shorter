# Shortify Production Scalability & Operations Guide

## 1. Redis Cache, Failover & Sessions

Shortify uses Laravel for Go's unified `cache`, `queue`, and `session` drivers, so you can move from database-backed local development to Redis in production strictly through environment variables in `.env`:

```env
REDIS_URL=redis://127.0.0.1:6379
REDIS_DB=0
REDIS_CACHE_DB=1

CACHE_STORE=redis
CACHE_FAILOVER_STORES=redis,database
QUEUE_CONNECTION=redis
SESSION_DRIVER=redis
```

Verify active stores and a live cache roundtrip at any time using:

```bash
go run . system:status
```

## 2. Queue Workers & Scheduled Tasks

Click recording (`RecordClick`), HTML `<title>` fetching (`FetchLinkMetadata`), and outbound signed webhook delivery (`DeliverWebhook`) run asynchronously on the configured queue.

Run dedicated horizontal queue workers and the scheduler process in production:

```bash
go run . queue:work
go run . schedule:work
```

Built-in scheduled jobs in `commands/schedule.go`:
- `links:prune-expired --days=30` (daily at `02:00` UTC) — deletes old expired links in chunks and invalidates slug cache.
- `analytics:aggregate-daily --days=2` (hourly) — maintains pre-aggregated daily rollups in `link_daily_stats`.

To backfill all historical days manually:

```bash
go run . analytics:aggregate-daily --all
```

## 3. Custom Domains (Branded Links) & TLS Proxy

1. Set `CUSTOM_DOMAIN_CNAME_TARGET` in `.env` to your public reverse-proxy hostname (e.g. `edge.shortify.example.com`).
2. Configure your edge proxy (Caddy, Nginx, or Cloudflare for SaaS) to terminate TLS for verified customer domains and forward the `Host` header unchanged to Shortify.
3. Shortify routes `/{code}` using `Host`-aware resolution (`ResolveLinkForHost`), ensuring slugs bound to custom domain `A` cannot be served under custom domain `B`.

## 4. Verifying Webhook Signatures (HMAC-SHA256)

Every webhook request carries these HTTP headers:
- `X-Shortify-Event`: e.g. `link.created`, `link.clicked`, `link.limit_reached`, or `webhook.test`
- `X-Shortify-Timestamp`: Unix timestamp in seconds
- `X-Shortify-Signature`: `sha256=<hex_hmac>`

Compute the expected signature in your consumer using:

```
HMAC-SHA256(secret, "<X-Shortify-Timestamp>.<raw_json_body>")
```
