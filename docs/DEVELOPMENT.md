# Architecture & HTTP API

**[English](DEVELOPMENT.md)** · **[Русский](ru/DEVELOPMENT.md)**  
[← README](../README.md) · [Deployment](DEPLOYMENT.md) · [Providers](PROVIDERS.md) · [License](../LICENSE)

## Overview

Bill Hub pairs a **Next.js 16.5 (Turbopack) + React 19.3** UI with a native **Go 1.26** backend compiled with `CGO_ENABLED=0` into the standalone bundle and backed by **PostgreSQL 18**.

- `app/` — thin Next.js App Router entrypoints ([app/page.tsx](../app/page.tsx), [app/login/page.tsx](../app/login/page.tsx), [app/layout.tsx](../app/layout.tsx)) and 11 native Go Route Handlers (`app/api/**/route.go`, `const MaxDuration`).
- `src/` — frontend structured with **Feature-Sliced Design (FSD)** and linted by [steiger.config.ts](../steiger.config.ts) (`pnpm lint:fsd`):
  - `src/shared/` — fetch client (`api`), domain models & validation (`lib`), base `Modal` (`ui`).
  - `src/entities/` — `meter` (`MeterDial`, `EmptyMeterDial`, `effectivePrevious`) and `receipt` (`ReceiptViewModal`, SVG/HTML receipt generator, unified download/print actions).
  - `src/features/` — `auth`, `account-editor`, `receipt-editor`, `receipt-payment`, `channel-check`, `provider-settings`, `reading-review`.
  - `src/widgets/` — `dashboard` shell, 4 view panels (`ReadingsView`, `ReceiptsView`, `ConnectionsView`, `HistoryView`), and `foo` / `bar` demo snapshot.
- [proxy.go](../proxy.go) — Next.js 16.5 Go Proxy (`nextjs.org/go/proxy`) matching `/api/:path*`: anti-spoofing, same-origin CSRF checks, and cookie verification.
- `internal/billhub/` — shared Go packages:
  - [config.go](../internal/billhub/config.go) — env validation (`APP_URL`, `DATABASE_URL`, auth secrets).
  - [auth.go](../internal/billhub/auth.go) — `scrypt-v1` (compatible with [lib/auth.mjs](../lib/auth.mjs)), HMAC-SHA256 sessions, rate limiter.
  - [http.go](../internal/billhub/http.go) — request validation, JSON/error helpers with security headers.
  - [db.go](../internal/billhub/db.go) — pure-Go PostgreSQL pool (`github.com/jackc/pgx/v5/stdlib`), atomic SQL claim.
  - [domain.go](../internal/billhub/domain.go) — account/meter/receipt validation, embedded `time/tzdata` (`Asia/Bishkek`).
  - [submission.go](../internal/billhub/submission.go), [gas.go](../internal/billhub/gas.go), [water.go](../internal/billhub/water.go), [heat.go](../internal/billhub/heat.go), [mydom.go](../internal/billhub/mydom.go) — single-dispatch guard, public portal adapters & SVG receipts.
- `db/`, `drizzle/` — Drizzle PostgreSQL schema ([db/schema.ts](../db/schema.ts)), `pg` pool ([db/postgres.mjs](../db/postgres.mjs)), SQL migrations ([drizzle/0000_init.sql](../drizzle/0000_init.sql)).

Single-household model: one fixed `owner` identity verified strictly from the signed session cookie.

## Why Go in Next.js + PostgreSQL

This project is also a practical sandbox to test how **Next.js 16.5 native Go runtimes** communicate with a React/Node frontend and **PostgreSQL 18** inside a single deployable repo:

1. **Request guard in compiled Go before Node/React ([proxy.go](../proxy.go)):**
   `proxy.go` runs in front of `/api/:path*` to set security headers, strip spoofed identity headers, enforce same-origin CSRF, and verify HMAC-SHA256 cookies before handlers execute:

   ```go
   var Config = proxy.Config{
   	Matcher: []proxy.Matcher{{Source: "/api/:path*"}},
   }

   func Proxy(w http.ResponseWriter, r *http.Request) {
   	if _, err := billhub.Identity(r, isMutating(r.Method)); err != nil {
   		billhub.WriteError(w, err)
   		return
   	}
   	proxy.Next(w)
   }
   ```

2. **Concurrent external I/O with goroutines ([providers/check/route.go](../app/api/providers/check/route.go)):**
   Checking multiple utility gateways runs in parallel using `sync.WaitGroup` + `r.Context()` timeouts, compiled into a single `CGO_ENABLED=0` binary inside `.next/standalone`:

   ```go
   const MaxDuration = 20

   wg.Add(2)
   go func() { defer wg.Done(); waterRes = billhub.CheckWaterMeters(ctx, waterAcc, nil) }()
   go func() { defer wg.Done(); gasRes = billhub.CheckGasStatus(ctx, gasAcc, nil) }()
   wg.Wait()
   ```

3. **Node ↔ Go interop over PostgreSQL 18 ([db.go](../internal/billhub/db.go), [migrate.mjs](../scripts/migrate.mjs)):**
   PostgreSQL removes SQLite's single-writer file lock between runtimes and containers: Node runs startup migrations under `pg_advisory_lock` (`pg`), SSR checks the same `scrypt-v1`/HMAC session cookie (`app/page.tsx`), and Go serves all API endpoints via `pgx/v5` with atomic single-dispatch locking:
   ```sql
   UPDATE utility_readings
   SET status = 'sending'
   WHERE id = $1 AND owner = $2 AND created = $3
     AND status IN ('draft', 'blocked', 'rejected')
   RETURNING id;
   ```

## HTTP API (`app/api/**/route.go`)

| Endpoint                    | Handler                                                         | Purpose                                                           |
| --------------------------- | --------------------------------------------------------------- | ----------------------------------------------------------------- |
| `GET /api/health`           | [health/route.go](../app/api/health/route.go)                   | HTTP + PostgreSQL liveness check                                  |
| `POST /api/auth/login`      | [auth/login/route.go](../app/api/auth/login/route.go)           | Verify `scrypt-v1` credentials, set cookie                        |
| `POST /api/auth/logout`     | [auth/logout/route.go](../app/api/auth/logout/route.go)         | Clear session cookie (`Max-Age=0`)                                |
| `GET /api/state`            | [state/route.go](../app/api/state/route.go)                     | Accounts, readings, and receipts                                  |
| `POST /api/accounts`        | [accounts/route.go](../app/api/accounts/route.go)               | Upsert account and meters                                         |
| `POST /api/readings`        | [readings/route.go](../app/api/readings/route.go)               | Save monthly draft validated against last confirmed reading       |
| `POST /api/submit`          | [submit/route.go](../app/api/submit/route.go)                   | Atomic single-dispatch submission (`{id,version,confirmed:true}`) |
| `GET /api/export`           | [export/route.go](../app/api/export/route.go)                   | JSON export                                                       |
| `GET /api/providers/check`  | [providers/check/route.go](../app/api/providers/check/route.go) | Read-only check of configured public provider channels            |
| `POST/DELETE /api/receipts` | [receipts/route.go](../app/api/receipts/route.go)               | Receipt CRUD                                                      |
| `POST /api/receipts/sync`   | [receipts/sync/route.go](../app/api/receipts/sync/route.go)     | Moy Dom / NESK receipt sync                                       |

Mutations require `Origin: <APP_URL>` and `Content-Type: application/json`.

## Submission State Machine

Only `draft`, `blocked`, or `rejected` can atomically transition to `sending` via `UPDATE ... RETURNING id`:

- `confirmed` — provider returned a valid confirmation response.
- `rejected` — explicit provider refusal; editable for resubmission.
- `blocked` — network write was not sent (portal unreachable or window closed).
- `unknown` / `sending` — outcome uncertain; retries and edits are locked until manual verification on the provider portal.

## Verification & Migrations

```bash
pnpm format:check   # Prettier
pnpm lint:docker    # @eslint/docker on Dockerfile
pnpm lint:fsd       # Steiger Feature-Sliced Design architecture lint
pnpm typecheck      # TypeScript 7 (tsc --noEmit)
pnpm test           # Node tests + go test ./...
pnpm build          # Next.js 16.5 Turbopack + Go standalone
pnpm test:smoke     # Live standalone HTTP + PostgreSQL smoke test
```

Set `TEST_DATABASE_URL` to run PostgreSQL integration tests (isolated temporary schemas/DBs). Schema updates go into [db/schema.ts](../db/schema.ts) and new numbered SQL files in `drizzle/`; never modify already applied SQL files (`scripts/migrate.mjs` enforces SHA-256 checksums under `pg_advisory_lock`).
