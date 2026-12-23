# Bill Hub

**[English](README.md)** · **[Русский](README.ru.md)**  
[Quick Start](#quick-start) · [Demo](#demo-mode) · [Decisions (ADR)](docs/DECISIONS.md) · [Architecture](docs/DEVELOPMENT.md) · [Testing](docs/TESTING.md) · [Deployment](docs/DEPLOYMENT.md) · [Providers](docs/PROVIDERS.md) · [MIT License](LICENSE)

Self-hosted personal dashboard for tracking and submitting utility meter readings (cold/hot water, gas, electricity) and storing receipts in Bishkek.

![Bill Hub interactive demo: meter reading entry with live consumption delta, submission review modal, Moy Dom receipts, and fluid Next.js 16 View Transitions](docs/public/demo-flow.gif)

_Recorded in built-in demo mode (`/?demo=1`) using synthetic `foo`/`bar` data — zero real accounts or personal details._

| Layer            | Stack                                                                                                         |
| ---------------- | ------------------------------------------------------------------------------------------------------------- |
| Frontend & Build | Next.js 16.5 (Turbopack), React 19.3, TypeScript 7, Feature-Sliced Design (Steiger), Node.js 24 LTS, pnpm 10  |
| API & Proxy      | Native Go Route Handlers (`app/api/**/route.go`) & Go Proxy ([proxy.go](proxy.go)), Go 1.26 (`CGO_ENABLED=0`) |
| Database         | PostgreSQL 18 (`pgx/v5` in Go, `pg` + Drizzle ORM in Node scripts)                                            |
| Packaging        | Multi-stage [Dockerfile](Dockerfile) (`@eslint/docker`), [compose.yaml](compose.yaml), GitHub Actions         |

## Why This Project Exists

It started with a very real everyday pain: fragmented, clunky municipal and state utility portals — different tabs, brittle forms, zero unified history, and monthly manual chore. So I built my own calm, self-hosted cabinet. Along the way, it naturally evolved into a hands-on engineering playground for testing **Go inside Next.js 16.5 (`route.go` / `proxy.go`)**, **TypeScript 7**, **FSD + Steiger**, **PostgreSQL 18**, and a full **Unit → Smoke → Playwright E2E** testing pyramid in one repo. Code examples & ADRs: [docs/DECISIONS.md](docs/DECISIONS.md) · [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md#why-go-in-nextjs--postgresql).

## Features

- Utility accounts, monthly meter readings, history, JSON export, and built-in demo mode.
- Strict input validation, preserved leading zeros, automatic previous-reading lookup from the last confirmed month.
- Native Go proxy (Go 1.22+ `http.ServeMux` policy router) & 15 Go API routes: `Origin` checks, `HttpOnly; SameSite=Strict` cookies, `scrypt-v1` auth, atomic PostgreSQL transactions & double-submit protection.
- Receipt archive, pure-Go PDF bill & payment receipt parser, Moy Dom unified breakdown & chronological feed, Homeline/Bishkekteploset reconciliation, SVG / printable A4 generator, and fluid React 19 / Next.js 16 View Transitions.

Readings are entered manually; periods and provider submission windows use `Asia/Bishkek`.

## Demo Mode

Click **«Открыть пример»** on the home page to load synthetic `foo` / `bar` data (`Foo Bar`, `ул. Foo, д. 1, кв. 2`, previous-month history, sample receipts). No database writes or provider requests are made in demo mode.

## Quick Start

Requires Git and Docker (`docker compose`).

```bash
git clone https://github.com/damilurg/bill-hub.git
cd bill-hub

# Creates .env with app & PostgreSQL credentials (prints admin password once)
docker run --rm -it --user "$(id -u):$(id -g)" -v "$PWD:/work" -w /work node:24-bookworm-slim \
  node scripts/setup.mjs --url http://localhost:3000

docker compose up -d --build
```

Open [http://localhost:3000](http://localhost:3000) and sign in as `admin`.

Live submissions are disabled by default (`LIVE_SUBMISSIONS_ENABLED=false`). After configuring your accounts, set `LIVE_SUBMISSIONS_ENABLED=true` in `.env` and run `docker compose up -d`. Every submission still requires explicit confirmation in the UI.

## Local Development

Requires Node.js 24 LTS, pnpm 10, Go 1.26+, and PostgreSQL (`DATABASE_URL` in `.env`).

```bash
pnpm install --frozen-lockfile
go mod download
node scripts/setup.mjs --url http://localhost:3000 --db-host localhost
pnpm dev
```

Checks:

```bash
pnpm format:check && pnpm lint:docker && pnpm lint:fsd && pnpm typecheck && pnpm test && pnpm build
```

## Documentation

Searchable VitePress docs site (GitHub Pages: `https://damilurg.github.io/bill-hub/`, local preview: `pnpm docs:dev`):

- [Tech Stack & Decisions (ADR)](docs/DECISIONS.md) ([RU](docs/ru/DECISIONS.md)) — Go routes, PostgreSQL 18, FSD + Steiger, pnpm 10 supply-chain security vs Yarn PnP.
- [Architecture & HTTP API](docs/DEVELOPMENT.md) ([RU](docs/ru/DEVELOPMENT.md)) — FSD layers, Go routes, `proxy.go`, submission state machine, migrations.
- [Testing Pyramid](docs/TESTING.md) ([RU](docs/ru/TESTING.md)) — Unit (`node:test` + `go test`), PostgreSQL integration, HTTP smoke, Playwright E2E.
- [Deployment & Operations](docs/DEPLOYMENT.md) ([RU](docs/ru/DEPLOYMENT.md)) — Docker Compose, Nginx/HTTPS ([nginx.conf.example](docs/nginx.conf.example)), backups, upgrades, password reset.
- [Providers & Public Data Sources](docs/PROVIDERS.md) ([RU](docs/ru/PROVIDERS.md)) — public portal contracts and limitations.

## License & Legal Disclaimer

- **MIT License ([LICENSE](LICENSE)):** provided **AS IS**, without warranty or liability of any kind.
- **No Affiliation:** unofficial open-source project; not affiliated with or endorsed by Bishkekvodokanal, Bishkekteploset, Gazprom Kyrgyzstan, OJSC NESK, Moy Dom / Bishkek City Hall, or any ISP. All trademarks belong to their respective owners.
- **Public Sources Only:** adapters use exclusively publicly accessible subscriber web forms and normal browser HTTP communication. No private APIs, leaked secrets, auth bypasses, or CAPTCHA bypasses exist in this codebase.
- **User Responsibility:** all submissions are user-initiated and explicitly confirmed; verify readings directly on official provider portals.
