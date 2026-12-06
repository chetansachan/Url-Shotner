# Deployment

Hosted on [Render](https://render.com) on the free plan (region: `oregon`).

| Component | Render service | Type | URL |
| --- | --- | --- | --- |
| API (Go) | `urlshort-api` | Web service (Docker, `backend/Dockerfile`) | https://urlshort-api-xafa.onrender.com |
| Web app | `urlshort-web` | Static site (`frontend`, pnpm build, publish `dist`) | https://urlshort-web.onrender.com |

## Data stores

- **PostgreSQL** - Neon free tier database, used as the durable store for short links and click counts. The connection string is supplied through the `DATABASE_URL` environment variable (with `sslmode=require`).
- **Redis / Key Value** - shared Render Key Value instance, used for the click-counter write-behind cache and rate limiting. All keys are namespaced with the `urlshort:` prefix (`urlshort:url:<code>`, `urlshort:clicks:<code>`, `urlshort:rl:<ip>`, `urlshort:clicks:dirty`).

## How deploys work

- Every push to `main` on `https://github.com/chetansachan/Url-Shotner` triggers an automatic deploy of both services (`autoDeploy: yes`).
- `VITE_API_BASE` on the static site points at the API host, so the browser bundle talks to `https://urlshort-api-xafa.onrender.com` directly (CORS is enabled on the API).
- Free instances sleep when idle; the first request afterwards takes 30-60 seconds while the container starts. The URL does not expire.

## Verification

```bash
curl -s https://urlshort-api-xafa.onrender.com/healthz        # -> ok
curl -s -X POST https://urlshort-api-xafa.onrender.com/api/shorten \
  -H 'content-type: application/json' \
  -d '{"url":"https://example.com"}'                          # -> short_url on the public https host
```
