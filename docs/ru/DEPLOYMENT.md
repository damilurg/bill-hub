# Развёртывание и обслуживание

**[English](../DEPLOYMENT.md)** · **[Русский](DEPLOYMENT.md)**  
[← README](../../README.ru.md) · [Архитектура](DEVELOPMENT.md) · [Поставщики](PROVIDERS.md) · [Nginx-конфиг](../nginx.conf.example) · [Лицензия](../../LICENSE)

## Конфигурация

Создайте `.env` (`0600`) через `scripts/setup.mjs` (см. [README](../../README.ru.md#быстрый-запуск)). Не добавляйте `.env` и бэкапы в Git.

| Переменная                 | Назначение                                                                                         |
| -------------------------- | -------------------------------------------------------------------------------------------------- |
| `APP_URL`                  | Внешний origin (`https://bills.example.com`) без пути. Используется для `Origin` и флага `Secure`. |
| `ADMIN_USERNAME`           | Логин владельца (по умолчанию `admin`).                                                            |
| `ADMIN_PASSWORD_HASH`      | `scrypt-v1`-хеш, создаётся через `setup.mjs`.                                                      |
| `SESSION_SECRET`           | Hex-секрет HMAC-SHA256 cookie. Смена завершает все сессии.                                         |
| `POSTGRES_USER`            | Пользователь PostgreSQL в [compose.yaml](../../compose.yaml) (по умолчанию `billhub`).             |
| `POSTGRES_PASSWORD`        | Пароль PostgreSQL.                                                                                 |
| `POSTGRES_DB`              | База PostgreSQL (по умолчанию `billhub`).                                                          |
| `DATABASE_URL`             | Строка `postgres://...` для Go (`pgx/v5`) и Node-скриптов (`pg`).                                  |
| `LIVE_SUBMISSIONS_ENABLED` | `false` по умолчанию; `true` разрешает подтверждённую отправку.                                    |
| `PORT`                     | Порт на хосте, проброшенный на `3000` (по умолчанию `3000`).                                       |

После правки `.env` пересоздайте контейнеры командой `docker compose up -d`.

Cookie: `HttpOnly; SameSite=Strict`, срок 7 дней (`Secure` на HTTPS). Лимит входа: 8 попыток за 15 минут.

## HTTPS через Nginx

1. Направьте DNS домена на сервер и получите TLS-сертификаты (Certbot).
2. Выполните `scripts/setup.mjs --url https://bills.example.com` и `docker compose up -d --build`.
3. Скопируйте [nginx.conf.example](../nginx.conf.example) в `/etc/nginx/conf.d/bill-hub.conf`, укажите домен и сертификаты, выполните `sudo nginx -t && sudo systemctl reload nginx`.

Порт приложения слушает только `127.0.0.1:3000`; PostgreSQL доступен только внутри Docker-сети. Без публичного домена оставьте `APP_URL=http://localhost:3000` и используйте `ssh -L 3000:127.0.0.1:3000 user@server`.

## Проверка состояния

```bash
docker compose ps
docker compose logs --tail 100 bill-hub
curl --fail http://127.0.0.1:3000/api/health
```

`GET /api/health` проверяет HTTP и таблицу `utility_accounts` в PostgreSQL.

## Бэкап и восстановление

### SQL-дамп PostgreSQL (`pg_dump`)

```bash
mkdir -p backups
docker compose exec -T postgres pg_dump -U "${POSTGRES_USER:-billhub}" "${POSTGRES_DB:-billhub}" > backups/bill-hub.sql
chmod 600 backups/bill-hub.sql
```

Восстановление:

```bash
docker compose stop bill-hub
docker compose exec -T postgres psql -U "${POSTGRES_USER:-billhub}" "${POSTGRES_DB:-billhub}" < backups/bill-hub.sql
docker compose start bill-hub
```

### Консистентный JSON-снапшот (`scripts/backup.mjs`)

Выполняет `REPEATABLE READ READ ONLY` транзакцию без `pg_dump` в образе приложения:

```bash
docker compose exec bill-hub node scripts/backup.mjs /app/backups/latest.json
docker compose cp bill-hub:/app/backups/latest.json ./backups/latest.json
chmod 600 ./backups/latest.json
```

## Обновление и сброс пароля

Обновление: сделайте бэкап, затем `git pull --ff-only && docker compose up -d --build`. Том `bill_hub_pgdata` (`/var/lib/postgresql`, стандарт PostgreSQL 18) сохраняется, миграции выполняются при старте. Не используйте `docker compose down -v`.

Сброс пароля: запустите `node /path/to/bill-hub/scripts/setup.mjs --url ...` во временной папке, перенесите `ADMIN_PASSWORD_HASH` и `SESSION_SECRET` в рабочий `.env` (не меняя `DATABASE_URL` и пароли Postgres), удалите временный файл и выполните `docker compose up -d`.
