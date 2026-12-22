# Tech Stack & Engineering Decisions (ADR)

**[English](DECISIONS.md)** · **[Русский](ru/DECISIONS.md)**

Concise record of the architectural and security choices behind Bill Hub.

## ADR-01: Native Go Routes & Proxy in Next.js 16.5

- **Choice:** `experimental.goRoutes: true`, `proxy.go` (`nextjs.org/go/proxy`), 11 `app/api/**/route.go` handlers, Go 1.26 (`CGO_ENABLED=0`).
- **Why:**
  - Explore real-world Node ↔ Go interop inside a single Next.js 16.5 repository and single container image.
  - Execute auth/CSRF guards (`proxy.go`) and parallel provider gateway checks (`sync.WaitGroup` + `context.WithTimeout`) in compiled Go without extra reverse proxies or sidecars.
  - Zero CGO overhead: standard library `net/http`, `time/tzdata` (`Asia/Bishkek`), and `golang.org/x/crypto/scrypt` compile statically.
- **Constraint:** Next.js 16.5 Go Proxy requires App Router only — the project must never introduce a `pages/` or `src/pages/` directory.

## ADR-02: PostgreSQL 18 over SQLite

- **Choice:** PostgreSQL 18 (`postgres:18-alpine`), `pgx/v5` in Go, `pg` + Drizzle ORM in Node scripts.
- **Why:**
  - Eliminates SQLite's single-writer lock across concurrent Go route handlers, Node migration/backup scripts, and container restarts.
  - Enables transactional advisory locks (`pg_advisory_lock`) for migration checksum verification and atomic `UPDATE ... RETURNING id` claims to prevent duplicate utility submissions.
  - Compatible with PostgreSQL 18's `/var/lib/postgresql` volume layout.

## ADR-03: TypeScript 7 & Node.js 24 LTS

- **Choice:** TypeScript `7.1.2` (Go-native compiler) and Node.js `24` LTS.
- **Why:**
  - Sub-second full project typechecking (`tsc --noEmit` in ~0.5s).
  - Node 24 native `--experimental-strip-types` and built-in `node:test` eliminate `ts-node`, `tsx`, and Jest/Vitest overhead for unit and DB tests.

## ADR-04: Feature-Sliced Design (FSD) + Steiger

- **Choice:** Frontend layers in `src/{shared,entities,features,widgets}` linted by `steiger` + `@feature-sliced/steiger-plugin` (`pnpm lint:fsd`), keeping Next.js App Router entrypoints thin in root `app/`.
- **Why:**
  - Breaks the 4,000-line dashboard monolith into cohesive, single-responsibility slices with explicit `index.ts` public APIs (`fsd/no-wildcard-exports: error`, `fsd/import-locality: error`).
  - Avoids `src/pages/` to remain compatible with Next.js 16.5 Go Proxy.

## ADR-05: pnpm 10 Security vs Yarn Berry Plug'n'Play (PnP)

- **Question:** Can we drop `node_modules` completely via Yarn Berry PnP or `pnpm node-linker=pnp`?
- **Evaluation:**
  - **Why `.zip` PnP is incompatible here:** Next.js 16.5 Go Routes generates `replace nextjs.org/go => ./node_modules/.pnpm/next@.../node_modules/next/go` in `go.mod`. The Go toolchain reads real files from disk and cannot mount `.pnp.cjs` virtual zip archives; Next.js Turbopack `output: 'standalone'` also materializes runtime files.
  - **What pnpm 10 gives instead:**
    - **Strict isolated store (`node-linker=isolated`, default):** prevents phantom dependencies just like Yarn PnP, while hard-linking from a single content-addressable store on disk.
    - **Exact pinned versions:** `save-exact=true` in `.npmrc` + `saveExact: true` in `pnpm-workspace.yaml`; zero `^` / `~` ranges in `package.json`.
    - **Supply-chain hardening in `pnpm-workspace.yaml`:**
      - `strictDepBuilds: true` + `onlyBuiltDependencies: [esbuild]` — blocks arbitrary transitive `postinstall` malware.
      - `enablePrePostScripts: false` — disables automatic pre/post lifecycle hooks.
      - `blockExoticSubdeps: true` — rejects git/tarball transitive dependencies.
      - `minimumReleaseAge: 1440` — 24-hour quarantine on newly published npm packages.
      - `trustPolicy: no-downgrade` — rejects packages whose publishing trust level regressed (scoped exception only for Algolia `@docsearch/*@4.7.1` optional subdeps inside VitePress 2.0 / Vite 8).

## ADR-06: Application, Accessibility (WCAG 2.2 AA / ISO) & Backend Standards

- **True SSR & Server-Side i18n (BCP 47 / RFC 5646):** `app/page.tsx` hydrates initial accounts, readings, and receipts directly from PostgreSQL on the server (eliminating initial client waterfalls). Locale (`ru` / `en`) is negotiated server-side from `bill_hub_locale` cookie or `Accept-Language`, rendered directly into `<html lang>`, metadata, and components via Server Action `setLocaleAction`.
- **WCAG 2.2 AA (ISO/IEC 40500):** skip-to-content link (`#main-content`), semantic landmarks (`aside`, `header`, `nav`, `main`, `footer`), `role="tablist"`/`role="tab"`, `aria-live="polite"` regions, unique `useId()` dialog titles with `aria-modal="true"`, AA contrast ratios (`≥ 4.5:1`), high-contrast `:focus-visible`, and `prefers-reduced-motion: reduce`.
- **Backend ISO / RFC Standards:** **RFC 9457** Problem Details (`application/problem+json`), **RFC 9562** UUIDv4 `X-Request-Id` correlation header, **BCP 47** `Content-Language`, **ISO 8601 / RFC 3339** UTC timestamps (`Asia/Bishkek` IANA TZ), and **ISO 4217** currency code (`KGS`) in exports.
- **Auth & Sessions:** `scrypt-v1` (`N=32768, r=8, p=1, keyLen=64`) password hashes, HMAC-SHA256 `HttpOnly; SameSite=Strict` cookies, fixed single-household `owner` identity, anti-spoofing header stripping in `proxy.go`, strict `Origin` + `Sec-Fetch-Site` + `Content-Type: application/json` checks on all mutations.
- **HTTP Headers:** `Content-Security-Policy` (`frame-ancestors 'none'`, `object-src 'none'`, `base-uri 'self'`), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin`, `Cache-Control: no-store` on API responses.
- **Container:** Multi-stage `Dockerfile` linted with `@eslint/docker` (`--max-warnings=0`, `docker/prefer-exec-form: error`), non-root `USER node`, `--read-only` root filesystem, `--cap-drop ALL`, `no-new-privileges`.
