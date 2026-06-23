# Feature Flag Engine

Runtime feature flags and lightweight A/B testing with instant broadcast across clients. A Go API stores flags in Redis, publishes changes over Pub/Sub, and exposes an SSE stream; the Next.js dashboard reflects updates without a refresh.

## Overview

- **Runtime toggles** — flip flags without redeploying
- **Deterministic A/B buckets** — consistent variant assignment per user
- **Redis Pub/Sub broadcast** — every connected dashboard hears changes immediately
- **SSE fan-out** — browser clients subscribe via `EventSource`

## Stack

Next.js 15 · Go 1.22 · Redis · Server-Sent Events

## Project layout

```
web/          # Next.js dashboard
api/          # Go REST + SSE API
docker-compose.yml
```

## Quick start

```bash
docker compose up --build
```

Open [http://localhost:3000](http://localhost:3000). Toggle a flag in one tab and watch another tab update in real time.

### Local development

```bash
# terminal 1 — Redis
docker run -p 6379:6379 redis:7-alpine

# terminal 2 — API
cd api && go run .

# terminal 3 — web
cd web && npm install && npm run dev
```

Set `NEXT_PUBLIC_API_URL=http://localhost:8080` in `web/.env.local`.

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/flags` | List all flags |
| POST | `/flags` | Create or update a flag |
| GET | `/flags/evaluate?key=&user_id=` | Evaluate flag for a user |
| GET | `/flags/stream` | SSE stream of flag updates |

## Tests & CI

```bash
cd api && go test ./...
cd web && npm test && npm run typecheck
```

GitHub Actions runs Go tests, Jest, and a Next.js production build on every push.

## License

MIT
