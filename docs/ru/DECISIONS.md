# Технологии и инженерные решения (ADR)

**[English](../DECISIONS.md)** · **[Русский](DECISIONS.md)**

Краткий реестр ключевых архитектурных и ИБ-решений в Bill Hub.

## ADR-01: Нативные Go-роуты и Go Proxy в Next.js 16.5

- **Выбор:** `experimental.goRoutes: true`, `proxy.go` (`nextjs.org/go/proxy`), 11 обработчиков `app/api/**/route.go`, Go 1.26 (`CGO_ENABLED=0`).
- **Почему:**
  - Практическая проверка межрантаймовой коммуникации Node ↔ Go в одном репозитории и одном Docker-образе.
  - Проверка авторизации/CSRF (`proxy.go`) и параллельный опрос шлюзов поставщиков (`sync.WaitGroup` + `context.WithTimeout`) в скомпилированном Go без отдельных sidecar-сервисов.
  - Статическая сборка без CGO: стандартный `net/http`, встроенный `time/tzdata` (`Asia/Bishkek`) и `golang.org/x/crypto/scrypt`.
- **Ограничение:** Go Proxy в Next.js 16.5 работает только с App Router — в проекте не должно быть каталогов `pages/` или `src/pages/`.

## ADR-02: PostgreSQL 18 вместо SQLite

- **Выбор:** PostgreSQL 18 (`postgres:18-alpine`), `pgx/v5` в Go, `pg` + Drizzle ORM в Node-скриптах.
- **Почему:**
  - Нет файловой блокировки на запись между Go API, Node-скриптами миграций/бэкапов и перезапусками контейнера.
  - `pg_advisory_lock` для безопасного наката миграций с проверкой SHA-256 и атомарный `UPDATE ... RETURNING id` для защиты от двойной отправки показаний.
  - Нативная схема тома PostgreSQL 18 (`/var/lib/postgresql`).

## ADR-03: TypeScript 7 и Node.js 24 LTS

- **Выбор:** TypeScript `7.1.2` (нативный Go-компилятор) и Node.js `24` LTS.
- **Почему:**
  - Полная проверка типов (`tsc --noEmit`) занимает около 0.5 секунды.
  - Встроенные `--experimental-strip-types` и `node:test` в Node 24 позволяют запускать TS-тесты без `ts-node`, `tsx` и лишних зависимостей.

## ADR-04: Feature-Sliced Design (FSD) + Steiger

- **Выбор:** Слои фронтенда `src/{shared,entities,features,widgets}` под контролем `steiger` + `@feature-sliced/steiger-plugin` (`pnpm lint:fsd`), а в корневом `app/` — только тонкие точки входа App Router.
- **Почему:**
  - Монолит на 4 000+ строк разбит на независимые слайсы со строгими `index.ts` (`fsd/no-wildcard-exports: error`, `fsd/import-locality: error`).
  - Отсутствие `src/pages/` сохраняет совместимость с Go Proxy Next.js 16.5.

## ADR-05: Безопасность pnpm 10 против Yarn Berry Plug'n'Play (PnP)

- **Вопрос:** Можно ли полностью отказаться от `node_modules` через Yarn Berry PnP или `pnpm node-linker=pnp`?
- **Разбор:**
  - **Почему `.zip`-режим PnP здесь не подходит:** Next.js 16.5 Go Routes прописывает в `go.mod` путь `replace nextjs.org/go => ./node_modules/.pnpm/next@.../node_modules/next/go`. Компилятор Go читает реальные файлы с диска и не умеет монтировать виртуальные `.pnp.cjs`/`.zip` архивы; сборка Next.js Turbopack `output: 'standalone'` также требует реальные файлы.
  - **Что даёт pnpm 10 взамен:**
    - **Строгий изолированный стор (`node-linker=isolated` по умолчанию):** так же, как Yarn PnP, полностью блокирует фантомные зависимости, при этом экономит диск за счёт hardlink из единого content-addressable хранилища.
    - **Точно зафиксированные версии:** `save-exact=true` в `.npmrc` и `saveExact: true` в `pnpm-workspace.yaml`; ни одного диапазона `^` / `~` в `package.json`.
    - **ИБ-защита цепочки поставок в `pnpm-workspace.yaml`:**
      - `strictDepBuilds: true` + `onlyBuiltDependencies: [esbuild]` — блокирует произвольные `postinstall`-скрипты транзитивных пакетов.
      - `enablePrePostScripts: false` — отключает автоматические pre/post-хуки.
      - `blockExoticSubdeps: true` — запрещает git/tarball-зависимости в поддереве.
      - `minimumReleaseAge: 1440` — 24-часовой карантин на свежеопубликованные версии в npm.
      - `trustPolicy: no-downgrade` — блокирует пакеты с понижением уровня доверия публикации (явное точечное исключение только для опциональных `@docsearch/*@4.7.1` внутри VitePress 2.0 / Vite 8).

## ADR-06: Информационная безопасность приложения и Docker

- **Аутентификация и сессии:** `scrypt-v1` (`N=32768, r=8, p=1, keyLen=64`), подпись cookie HMAC-SHA256 (`HttpOnly; SameSite=Strict`), очистка поддельных заголовков в `proxy.go`, проверка `Origin` + `Sec-Fetch-Site` + `Content-Type: application/json` на всех мутациях.
- **HTTP-заголовки:** `Content-Security-Policy` (`frame-ancestors 'none'`, `object-src 'none'`, `base-uri 'self'`), `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin`, `Cache-Control: no-store` на API.
- **Контейнер:** Multi-stage `Dockerfile` под строгим `@eslint/docker` (`--max-warnings=0`, `docker/prefer-exec-form: error`), непривилегированный `USER node`, `--read-only`, `--cap-drop ALL`, `no-new-privileges`.
