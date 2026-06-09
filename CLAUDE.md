# taskboard-mongo — quikdb-frame project

## Architecture
This is a multi-service project built with quikdb-frame.
Each service is a Go binary in services/. Shared code lives in shared/.

## Service rules
- api services: REST endpoints + business logic. One domain per service.
- web service: Preact frontend. Pure client-side. No SSR.
- ws services: WebSocket. Gateway routes events, workers process them.
- worker services: Background jobs. Queue consumers or cron.

## Strict rules
- All Go services: CGO_ENABLED=0, single static binary, scratch Docker image
- All services read PORT from environment
- All HTTP services have GET /health returning JSON with status
- NO node_modules in production images. Node is build-time only for web.
- NO interpreted runtimes in production containers
- Database access through shared/db/ only
- Auth tokens validated by shared/auth/middleware.go
- Payment webhooks must verify signatures before processing
- All financial operations must be idempotent
- Graceful shutdown on SIGTERM in every service
