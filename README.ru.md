# Bill Hub

**[English](README.md)** · **[Русский](README.ru.md)**  
[Быстрый запуск](#быстрый-запуск) · [Демо](#демо-режим) · [Решения (ADR)](docs/ru/DECISIONS.md) · [Архитектура](docs/ru/DEVELOPMENT.md) · [Тестирование](docs/ru/TESTING.md) · [Развёртывание](docs/ru/DEPLOYMENT.md) · [Поставщики](docs/ru/PROVIDERS.md) · [Лицензия MIT](LICENSE)

Личный self-hosted кабинет для учёта и передачи показаний коммунальных счётчиков (холодная/горячая вода, газ, свет) и архива квитанций в Бишкеке.

![Демо Bill Hub: ввод показаний с живым расчётом разницы, проверка перед отправкой, квитанции «Мой дом» и плавные переходы Next.js 16 View Transitions](docs/public/demo-flow.gif)

_Записано во встроенном демо-режиме (`/?demo=1`) на вымышленных данных `foo`/`bar` — без реальных лицевых счетов и персональных данных._

| Слой              | Стек                                                                                                         |
| ----------------- | ------------------------------------------------------------------------------------------------------------ |
| Фронтенд и сборка | Next.js 16.5 (Turbopack), React 19.3, TypeScript 7, Feature-Sliced Design (Steiger), Node.js 24 LTS, pnpm 10 |
| API и Proxy       | Нативные Go-роуты (`app/api/**/route.go`) и Go Proxy ([proxy.go](proxy.go)), Go 1.26 (`CGO_ENABLED=0`)       |
| База данных       | PostgreSQL 18 (`pgx/v5` в Go, `pg` + Drizzle ORM в Node-скриптах)                                            |
| Инфраструктура    | Multi-stage [Dockerfile](Dockerfile) (`@eslint/docker`), [compose.yaml](compose.yaml), GitHub Actions        |

## История и зачем этот проект

Всё началось с обычной бытовой боли — неудобных, разрозненных сайтов коммунальных и госслужб: куча вкладок, ломкие формы, нет нормальной истории и каждый месяц одна и та же рутина. Захотелось написать свой спокойный self-hosted кабинет, и в процессе проект естественно превратился в живой стенд, где всё это можно обкатывать на **нативном Go внутри Next.js 16.5 (`route.go` / `proxy.go`)**, **PostgreSQL 18**, **TypeScript 7**, **FSD + Steiger** и полной пирамиде тестов (**Unit → Smoke → Playwright E2E**). Примеры и ADR-разбор: [docs/ru/DECISIONS.md](docs/ru/DECISIONS.md) · [docs/ru/DEVELOPMENT.md](docs/ru/DEVELOPMENT.md#зачем-здесь-go-в-nextjs-и-postgresql).

## Возможности

- Лицевые счета, показания по месяцам, история, JSON-экспорт и встроенный демо-режим.
- Строгая валидация чисел, сохранение ведущих нулей, автоматическая подстановка прошлых подтверждённых показаний.
- Нативный Go proxy (декларативный `http.ServeMux` роутер) и 15 Go-роутов: проверка `Origin`, `HttpOnly; SameSite=Strict` cookie, `scrypt-v1`, транзакции и атомарная защита от двойной отправки в PostgreSQL.
- Архив квитанций, pure-Go PDF-парсер квитанций и банковских чеков, лента «Мой дом», сверка Бишкектеплосети и Homeline, генерация SVG/A4 чеков и плавные переходы Next.js 16 / React 19 View Transitions.

Показания вводятся вручную; периоды и окна приёма считаются в `Asia/Bishkek`.

## Демо-режим

Кнопка **«Открыть пример»** на главной странице загружает вымышленные данные (`Foo Bar`, `ул. Foo, д. 1, кв. 2`, историю за прошлый месяц и тестовые квитанции). Записи в БД и запросы поставщикам в демо-режиме отключены.

## Быстрый запуск

Нужны Git и Docker (`docker compose`).

```bash
git clone https://github.com/damilurg/bill-hub.git
cd bill-hub

# Создаёт .env с паролями приложения и PostgreSQL (пароль выводится один раз)
docker run --rm -it --user "$(id -u):$(id -g)" -v "$PWD:/work" -w /work node:24-bookworm-slim \
  node scripts/setup.mjs --url http://localhost:3000

docker compose up -d --build
```

Откройте [http://localhost:3000](http://localhost:3000) и войдите под логином `admin`.

Живая отправка выключена по умолчанию (`LIVE_SUBMISSIONS_ENABLED=false`). После настройки счетов установите `LIVE_SUBMISSIONS_ENABLED=true` в `.env` и выполните `docker compose up -d`. Каждая отправка требует явного подтверждения в интерфейсе.

## Локальная разработка

Нужны Node.js 24 LTS, pnpm 10, Go 1.26+ и PostgreSQL (`DATABASE_URL` в `.env`).

```bash
pnpm install --frozen-lockfile
go mod download
node scripts/setup.mjs --url http://localhost:3000 --db-host localhost
pnpm dev
```

Проверки:

```bash
pnpm format:check && pnpm lint:docker && pnpm lint:fsd && pnpm typecheck && pnpm test && pnpm build
```

## Документация

Поисковый сайт документации на VitePress (GitHub Pages: `https://damilurg.github.io/bill-hub/`, локально: `pnpm docs:dev`):

- [Технологии и решения (ADR)](docs/ru/DECISIONS.md) ([EN](docs/DECISIONS.md)) — Go-роуты, PostgreSQL 18, FSD + Steiger, ИБ в pnpm 10 против Yarn PnP.
- [Архитектура и HTTP API](docs/ru/DEVELOPMENT.md) ([EN](docs/DEVELOPMENT.md)) — слои FSD, Go-роуты, `proxy.go`, состояния отправки, миграции.
- [Пирамида тестирования](docs/ru/TESTING.md) ([EN](docs/TESTING.md)) — юнит (`node:test` + `go test`), интеграция PostgreSQL, HTTP smoke, Playwright E2E.
- [Развёртывание и обслуживание](docs/ru/DEPLOYMENT.md) ([EN](docs/DEPLOYMENT.md)) — Docker Compose, Nginx/HTTPS ([nginx.conf.example](docs/nginx.conf.example)), бэкапы, обновление, сброс пароля.
- [Поставщики и открытые источники](docs/ru/PROVIDERS.md) ([EN](docs/PROVIDERS.md)) — публичные веб-контракты и ограничения.

## Лицензия и правовая оговорка

- **Лицензия MIT ([LICENSE](LICENSE)):** предоставляется **«КАК ЕСТЬ» (AS IS)**, без гарантий и ответственности автора.
- **Нет аффилированности:** независимый open-source проект, не связанный с Бишкекводоканалом, Бишкектеплосетью, Газпром Кыргызстан, ОАО «НЭСК», Мэрией г. Бишкек / «Мой дом» или интернет-провайдерами. Все товарные знаки принадлежат их правообладателям.
- **Только открытые данные:** используются исключительно публичные веб-формы и стандартный HTTP-обмен, видимый любому абоненту в браузере. Закрытых API, секретных ключей, обхода авторизации или CAPTCHA в проекте нет.
- **Ответственность пользователя:** отправки инициируются и подтверждаются вручную; сверяйте показания на официальных сайтах поставщиков.
