# Архитектура и HTTP API

**[English](../DEVELOPMENT.md)** · **[Русский](DEVELOPMENT.md)**  
[← README](../../README.ru.md) · [Развёртывание](DEPLOYMENT.md) · [Поставщики](PROVIDERS.md) · [Лицензия](../../LICENSE)

## Обзор

Bill Hub объединяет UI на **Next.js 16.5 (Turbopack) + React 19.3** и нативный бэкенд на **Go 1.26**, компилируемый с `CGO_ENABLED=0` в standalone-сборку поверх **PostgreSQL 18**.

- `app/` — тонкие точки входа Next.js App Router ([app/page.tsx](../../app/page.tsx), [app/login/page.tsx](../../app/login/page.tsx), [app/layout.tsx](../../app/layout.tsx)) и 11 нативных Go Route Handlers (`app/api/**/route.go`, `const MaxDuration`).
- `src/` — фронтенд по **Feature-Sliced Design (FSD)** с проверкой через [steiger.config.ts](../../steiger.config.ts) (`pnpm lint:fsd`):
  - `src/shared/` — клиент запросов (`api`), доменные типы и валидация (`lib`), базовая `Modal` (`ui`).
  - `src/entities/` — `meter` (`MeterDial`, `EmptyMeterDial`, `effectivePrevious`) и `receipt` (`ReceiptViewModal`, генератор SVG/HTML квитанций, общие действия скачивания/печати).
  - `src/features/` — `auth`, `account-editor`, `receipt-editor`, `receipt-payment`, `channel-check`, `provider-settings`, `reading-review`.
  - `src/widgets/` — оболочка `dashboard`, 4 экрана (`ReadingsView`, `ReceiptsView`, `ConnectionsView`, `HistoryView`) и демо-набор `foo` / `bar`.
- [proxy.go](../../proxy.go) — Next.js 16.5 Go Proxy (`nextjs.org/go/proxy`) на `/api/:path*`: защита от подмены заголовков, CSRF-проверка `Origin` и валидация cookie.
- `internal/billhub/` — общее Go-ядро:
  - [config.go](../../internal/billhub/config.go) — валидация `APP_URL`, `DATABASE_URL` и секретов.
  - [auth.go](../../internal/billhub/auth.go) — `scrypt-v1` (совместим с [lib/auth.mjs](../../lib/auth.mjs)), HMAC-SHA256 сессии, лимит попыток входа.
  - [http.go](../../internal/billhub/http.go) — чтение/валидация запросов, JSON и ошибки с заголовками безопасности.
  - [db.go](../../internal/billhub/db.go) — пул PostgreSQL (`github.com/jackc/pgx/v5/stdlib`), атомарный SQL-claim.
  - [domain.go](../../internal/billhub/domain.go) — валидация счетов/счётчиков/квитанций, встроенный `time/tzdata` (`Asia/Bishkek`).
  - [submission.go](../../internal/billhub/submission.go), [gas.go](../../internal/billhub/gas.go), [water.go](../../internal/billhub/water.go), [heat.go](../../internal/billhub/heat.go), [mydom.go](../../internal/billhub/mydom.go) — идемпотентность отправки, адаптеры публичных порталов и SVG-квитанции.
- `db/`, `drizzle/` — схема Drizzle ([db/schema.ts](../../db/schema.ts)), пул `pg` ([db/postgres.mjs](../../db/postgres.mjs)), SQL-миграции ([drizzle/0000_init.sql](../../drizzle/0000_init.sql)).

Модель одного домохозяйства: фиксированный владелец `owner` определяется только подписанной cookie-сессией.

## Зачем здесь Go в Next.js и PostgreSQL

Идейно проект служит живой площадкой, чтобы пощупать на реальной задаче **нативный Go-рантайм Next.js 16.5** и межрантаймовую коммуникацию (Node.js ↔ Go ↔ PostgreSQL) в одном репозитории:

1. **Перехват запросов в скомпилированном Go до Node/React ([proxy.go](../../proxy.go)):**
   `proxy.go` стоит перед `/api/:path*`, выставляет заголовки безопасности, сбрасывает поддельные заголовки авторизации, проверяет `Origin` и HMAC-SHA256 cookie ещё на входе:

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

2. **Параллельный опрос шлюзов на горутинах ([providers/check/route.go](../../app/api/providers/check/route.go)):**
   Сверка нескольких порталов выполняется конкурентно через `sync.WaitGroup` + `r.Context()`, при этом все 11 роутов собираются в один `CGO_ENABLED=0` бинарник внутри `.next/standalone`:

   ```go
   const MaxDuration = 20

   wg.Add(2)
   go func() { defer wg.Done(); waterRes = billhub.CheckWaterMeters(ctx, waterAcc, nil) }()
   go func() { defer wg.Done(); gasRes = billhub.CheckGasStatus(ctx, gasAcc, nil) }()
   wg.Wait()
   ```

3. **Общий PostgreSQL 18 для Node и Go ([db.go](../../internal/billhub/db.go), [migrate.mjs](../../scripts/migrate.mjs)):**
   В отличие от SQLite-файла, PostgreSQL даёт нормальный конкурентный доступ из разных процессов и контейнеров: Node накатывает миграции под `pg_advisory_lock` (`pg`) и проверяет ту же `scrypt-v1`/HMAC cookie на SSR (`app/page.tsx`), а Go обслуживает API через `pgx/v5` с атомарной блокировкой двойной отправки:
   ```sql
   UPDATE utility_readings
   SET status = 'sending'
   WHERE id = $1 AND owner = $2 AND created = $3
     AND status IN ('draft', 'blocked', 'rejected')
   RETURNING id;
   ```

## HTTP API (`app/api/**/route.go`)

| Эндпоинт                    | Обработчик                                                         | Назначение                                                  |
| --------------------------- | ------------------------------------------------------------------ | ----------------------------------------------------------- |
| `GET /api/health`           | [health/route.go](../../app/api/health/route.go)                   | Проверка HTTP и PostgreSQL                                  |
| `POST /api/auth/login`      | [auth/login/route.go](../../app/api/auth/login/route.go)           | Проверка `scrypt-v1`, установка cookie                      |
| `POST /api/auth/logout`     | [auth/logout/route.go](../../app/api/auth/logout/route.go)         | Очистка cookie (`Max-Age=0`)                                |
| `GET /api/state`            | [state/route.go](../../app/api/state/route.go)                     | Счета, показания и квитанции                                |
| `POST /api/accounts`        | [accounts/route.go](../../app/api/accounts/route.go)               | Сохранение счёта и счётчиков                                |
| `POST /api/readings`        | [readings/route.go](../../app/api/readings/route.go)               | Сохранение черновика с проверкой последнего подтверждённого |
| `POST /api/submit`          | [submit/route.go](../../app/api/submit/route.go)                   | Атомарная отправка (`{id,version,confirmed:true}`)          |
| `GET /api/export`           | [export/route.go](../../app/api/export/route.go)                   | Экспорт JSON                                                |
| `GET /api/providers/check`  | [providers/check/route.go](../../app/api/providers/check/route.go) | Сверка открытых каналов для настроенных в БД счетов         |
| `POST/DELETE /api/receipts` | [receipts/route.go](../../app/api/receipts/route.go)               | CRUD квитанций                                              |
| `POST /api/receipts/sync`   | [receipts/sync/route.go](../../app/api/receipts/sync/route.go)     | Синхронизация квитанций «Мой дом» / НЭСК                    |

Мутации требуют `Origin: <APP_URL>` и `Content-Type: application/json`.

## Состояния отправки

Только `draft`, `blocked` или `rejected` могут атомарно перейти в `sending` через `UPDATE ... RETURNING id`:

- `confirmed` — получено подтверждение поставщика.
- `rejected` — явный отказ поставщика; черновик можно исправить и отправить заново.
- `blocked` — запись не отправлялась (портал недоступен или окно приёма закрыто).
- `unknown` / `sending` — результат неясен; повтор и редактирование заблокированы до ручной сверки у поставщика.

## Проверки и миграции

```bash
pnpm format:check   # Prettier
pnpm lint:docker    # @eslint/docker на Dockerfile
pnpm lint:fsd       # Steiger (линтер архитектуры Feature-Sliced Design)
pnpm typecheck      # TypeScript 7 (tsc --noEmit)
pnpm test           # Node-тесты + go test ./...
pnpm build          # Next.js 16.5 Turbopack + Go standalone
pnpm test:smoke     # Сквозной HTTP smoke-тест на standalone + PostgreSQL
```

Для интеграционных тестов PostgreSQL задайте `TEST_DATABASE_URL` (используются изолированные временные схемы/БД). Изменения схемы вносятся в [db/schema.ts](../../db/schema.ts) и новые нумерованные SQL-файлы в `drizzle/`; уже применённые файлы не редактируются (`scripts/migrate.mjs` проверяет SHA-256 под `pg_advisory_lock`).
