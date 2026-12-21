# Пирамида тестирования

**[English](../TESTING.md)** · **[Русский](TESTING.md)**

В Bill Hub выстроена классическая трёхслойная пирамида тестирования плюс статические проверки архитектуры и ИБ.

## Слои

| Слой                     | Инструменты                              | Что проверяет                                                                                     | Команда           |
| ------------------------ | ---------------------------------------- | ------------------------------------------------------------------------------------------------- | ----------------- |
| **Статика и ИБ**         | Prettier, `@eslint/docker`, Steiger, TS7 | Форматирование, строгий lint `Dockerfile`, границы FSD, типы TypeScript 7, `go vet`, `pnpm audit` | `pnpm typecheck`  |
| **Юнит-тесты**           | `node:test`, `go test`                   | Доменная валидация, `scrypt`/HMAC, SVG/HTML квитанции, FSD-модели, адаптеры с моками              | `pnpm test:unit`  |
| **Интеграция и Smoke**   | PostgreSQL 18 + standalone Next.js + Go  | Миграции и SHA-256, гонка атомарного claim в Go, роуты Go с БД, HTTP smoke с рестартом            | `pnpm test:smoke` |
| **Браузерные E2E-тесты** | Playwright (Chromium)                    | Демо-режим (`foo`/`bar`), вход/ошибка пароля, CRUD счетов/показаний/квитанций, перезагрузка, exit | `pnpm test:e2e`   |

## Локальный запуск

Юнит-тесты (без внешних сервисов):

```bash
pnpm test:unit
```

Полный прогон с PostgreSQL (интеграция + HTTP smoke + Playwright E2E):

```bash
export TEST_DATABASE_URL="postgres://billhub:password@127.0.0.1:5432/billhub_test?sslmode=disable"
export SMOKE_DATABASE_URL="$TEST_DATABASE_URL"
export E2E_DATABASE_URL="$TEST_DATABASE_URL"

pnpm build
pnpm test:unit
pnpm test:smoke
pnpm test:e2e
```

Каждый набор тестов создаёт и удаляет изолированную временную схему или БД — рабочие данные не затрагиваются.
