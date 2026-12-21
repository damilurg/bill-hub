# Testing Pyramid

**[English](TESTING.md)** · **[Русский](ru/TESTING.md)**

Bill Hub follows a three-layer testing pyramid plus static architecture and security gates.

## Layers

| Layer                 | Tooling                                  | Scope                                                                                          | Command           |
| --------------------- | ---------------------------------------- | ---------------------------------------------------------------------------------------------- | ----------------- |
| **Static & Security** | Prettier, `@eslint/docker`, Steiger, TS7 | Formatting, strict Dockerfile lint, FSD boundaries, TypeScript 7 types, `go vet`, `pnpm audit` | `pnpm typecheck`  |
| **Unit Tests**        | `node:test`, `go test`                   | Domain validation, `scrypt`/HMAC auth, SVG/HTML receipts, FSD pure models, mocked adapters     | `pnpm test:unit`  |
| **Integration/Smoke** | PostgreSQL 18 + standalone Next.js + Go  | Real DB migrations & checksums, atomic Go claim race, Go route E2E, HTTP restart persistence   | `pnpm test:smoke` |
| **Browser E2E**       | Playwright (Chromium)                    | Demo mode (`foo`/`bar`), login errors & auth, account/reading/receipt CRUD, reload & logout    | `pnpm test:e2e`   |

## Running Locally

Unit tests (zero external services required):

```bash
pnpm test:unit
```

Full integration, smoke, and Playwright E2E against PostgreSQL:

```bash
export TEST_DATABASE_URL="postgres://billhub:password@127.0.0.1:5432/billhub_test?sslmode=disable"
export SMOKE_DATABASE_URL="$TEST_DATABASE_URL"
export E2E_DATABASE_URL="$TEST_DATABASE_URL"

pnpm build
pnpm test:unit
pnpm test:smoke
pnpm test:e2e
```

Every database test suite creates and drops an isolated temporary schema or database — production data is never touched.
