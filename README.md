# Finance Analyzer (Go)

Сервис «Анализатор финансов» — минимальный **production‑like backend** на Go: пользователи и роли (RBAC), PostgreSQL, миграции, structured logging, фоновые задачи (воркер), REST API с единым форматом ошибок.


---

## Домен и ключевые сущности

Сервис хранит финансовые данные пользователей и делает агрегированные отчёты:

- **User** — пользователь (email, password hash, role).
- **Transaction** — транзакция пользователя (income/expense), категория, сумма (в копейках), валюта, дата.
- **Budget** — месячный лимит по категории (например, `food` на `2026-01`).
- **Report** — агрегированный месячный отчёт (доход/расход и расходы по категориям). Отчёты обновляет фоновый воркер.

### Роли (RBAC)

- `user` — обычный пользователь: работает **только со своими** транзакциями/бюджетами/отчётами.
- `analyst` — аналитик: может **читать отчёты** (read‑only) для любого пользователя или по всем пользователям (для дашбордов), но **не может** читать/менять чужие транзакции.
- `admin` — админ: доступ ко всем данным + управление ролями.

---

## Значимые use cases (3–6)

1) **Регистрация и логин** (user): создать аккаунт, получить JWT.
2) **Добавление транзакции** (user/admin): создать доход/расход.
3) **Просмотр списка транзакций с пагинацией** (user/admin): показать свои транзакции.
4) **Установка бюджета** (user): задать лимит на категорию в месяце.
5) **Фоновая генерация отчётов** (system/worker): собрать отчёт за месяц и сохранить в БД.
6) **Управление ролями** (admin): назначить пользователю роль.

---

## Component diagram (C4: Component level)

![Component diagram](docs/component-diagram.png)

---

## Запуск (Docker Compose)

Требования: **Docker + Docker Compose**.

```bash
# 1) поднять всё (PostgreSQL + миграции + API + worker)
docker compose up --build

# API будет доступно:
# http://localhost:8080
```

### Данные по умолчанию

В `docker-compose.yml` задаётся сид‑админ:
- email: `admin@example.com`
- пароль: `admin12345`

Логи пишутся в `./logs/`:
- `logs/api.json`
- `logs/worker.json`

---

## Конфигурация

Конфигурация приложения задаётся через переменные окружения.  

Переменные могут быть заданы:
- в `.env` файле
- в окружении ОС
- через Docker / docker-compose / CI

---

### Общие

| Variable | Default | Description |
|---|---|---|
| `ENV` | `dev` | Текущая среда выполнения (`dev`, `test`, `prod`) |

---

### HTTP

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8080` | Адрес и порт HTTP-сервера |
| `HTTP_READ_TIMEOUT` | `5s` | Таймаут чтения запроса |
| `HTTP_WRITE_TIMEOUT` | `10s` | Таймаут записи ответа |
| `HTTP_IDLE_TIMEOUT` | `60s` | Таймаут keep-alive соединений |
| `HTTP_CORS_ORIGINS` | `*` | Разрешённые CORS origins |

---

### Database

| Variable | Default | Description |
|---|---|---|
| `DB_DSN` | `postgres://postgres:postgres@localhost:5432/finance?sslmode=disable` | Строка подключения к PostgreSQL |

---

### Auth

| Variable | Default | Description |
|---|---|---|
| `JWT_SECRET` | `dev-secret-change-me` | Секрет для подписи JWT |
| `JWT_TTL` | `24h` | Время жизни access-токена |
| `BCRYPT_COST` | `12` | Cost-фактор для хеширования паролей |
| `ADMIN_SEED_EMAIL` | `admin@example.com` | Email администратора для начального сидирования |
| `ADMIN_SEED_PASSWORD` | `admin12345` | Пароль администратора для начального сидирования |

---

### Worker

| Variable | Default | Description |
|---|---|---|
| `WORKER_INTERVAL` | `1m` | Интервал запуска фонового воркера генерации отчётов |

---

### Logging

| Variable | Default | Description |
|---|---|---|
| `LOG_FILE` | `./logs/app.json` | Путь к файлу логов |
| `LOG_LEVEL` | `info` | Уровень логирования (`debug`, `info`, `warn`, `error`) |

---

### Example `.env`

```env
ENV=dev

HTTP_ADDR=:8080
HTTP_READ_TIMEOUT=5s
HTTP_WRITE_TIMEOUT=10s
HTTP_IDLE_TIMEOUT=60s
HTTP_CORS_ORIGINS=*

DB_DSN=postgres://postgres:postgres@localhost:5432/finance?sslmode=disable

JWT_SECRET=change-me
JWT_TTL=24h
BCRYPT_COST=12
ADMIN_SEED_EMAIL=admin@example.com
ADMIN_SEED_PASSWORD=admin12345

WORKER_INTERVAL=1m

LOG_FILE=./logs/app.json
LOG_LEVEL=info
```


# Finance Analyzer API

## Health

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Проверка статуса сервиса |

---

## Auth

| Method | Path | Description |
|---|---|---|
| POST | `/auth/login` | Аутентификация пользователя, получение JWT |

---

## Users

| Method | Path | Description |
|---|---|---|
| POST | `/users` | Регистрация пользователя |
| GET | `/users` | Список пользователей (пагинация через query) |
| GET | `/users/{id}` | Получить пользователя по id |
| PATCH | `/users/{id}/role` | Обновить роль пользователя |

---

## Transactions

| Method | Path | Description |
|---|---|---|
| POST | `/transactions` | Создать транзакцию |
| GET | `/transactions` | Список транзакций (фильтры/пагинация через query) |
| GET | `/transactions/{id}` | Получить транзакцию по id |

---

## Budgets

| Method | Path | Description |
|---|---|---|
| POST | `/budgets` | Создать или обновить бюджет |
| GET | `/budgets` | Список бюджетов (пагинация через query) |
| GET | `/budgets/{id}` | Получить бюджет по id |

---

## Reports

| Method | Path | Description |
|---|---|---|
| GET | `/reports` | Список отчётов (пагинация/фильтры через query) |
| GET | `/reports/{id}` | Получить отчёт по id |


## Бизнес‑правила (в service layer)

**BR‑1: Budget exceeded (409)**
- Если транзакция `expense` и на месяц+категория есть бюджет, то сумма расходов + новая транзакция **не может превышать лимит**.
- Если нарушено → `409 {code: "BUDGET_EXCEEDED"}`.

**BR‑2: Доступ к чужим данным (403)**
- `user` видит/меняет **только свои** сущности.
- `admin` видит все.
- `analyst` видит **только отчёты** для любого пользователя.

**BR‑3: Роль меняет только admin (403/422)**
- `PATCH /users/{id}/role` доступен только `admin`.
- Недопустимая роль → `422 {code: "INVALID_ROLE"}`.

---

## User stories + критерии приёмки (Given—When—Then)

| Story ID | Краткое описание | Эндпоинты | Критерии приёмки (GWT) | Бизнес‑правила | Юнит‑тесты (ключевые) | Негативные кейсы |
|---|---|---|---|---|---|---|
| ST‑1 | Пользователь регистрируется | `POST /users` | Given email уникальный и пароль ≥ 8 — When POST /users — Then 201 и user.id создан | Email уникален; пароль не слабый | `TestAuthService_Register_WeakPassword` | 422 слабый пароль; 409 email занят |
| ST‑2 | Пользователь логинится и получает JWT | `POST /auth/login` | Given пользователь существует и пароль верный — When POST /auth/login — Then 200 и access_token выдан | Неверные креды → 401 | `TestAuthService_Login_InvalidCredentials_NotFound`, `TestAuthService_Login_Success` | 401 неверный email/пароль |
| ST‑3 | Пользователь получает свой профиль | `GET /users/{id}` | Given аутентифицирован и id=requester — When GET /users/{id} — Then 200 и данные пользователя | user может читать только себя | `TestUserService_GetByID_SelfAllowed` | 403 доступ к чужому; 401 без токена |
| ST‑4 | Пользователь смотрит список пользователей | `GET /users` | Given роль=admin — When GET /users — Then 200 и список пользователей | Только admin | `TestUserService_List_AdminOnly` | 403 не admin |
| ST‑5 | Админ меняет роль пользователя | `PATCH /users/{id}/role` | Given роль=admin — When PATCH /users/{id}/role — Then 200 и роль изменена | Только admin; роль валидна | `TestUserService_UpdateRole_ForbiddenForNonAdmin`, `TestUserService_UpdateRole_AdminSuccess` | 403 не admin; 422 роль невалидна; 404 нет пользователя |
| ST‑6 | Пользователь создаёт транзакцию | `POST /transactions` | Given роль=user и валидный payload — When POST /transactions — Then 201 и транзакция создана с user_id=requester | user создаёт только себе; дата не в будущем | `TestTransactionCreate_NoBudget_AllowsCreate` | 422 невалидные данные; 403 попытка создать другому |
| ST‑7 | Бюджет ограничивает расходы | `POST /transactions` (expense) + `POST /budgets` | Given есть budget — When POST /transactions expense — Then либо 201, либо 409 | BR‑1 Budget exceeded | `TestTransactionCreate_BudgetExceeded` | 409 превышение лимита |
| ST‑8 | Пользователь смотрит список транзакций | `GET /transactions` | Given аутентифицирован — When GET /transactions — Then 200 и только свои транзакции | user только свои; admin может фильтровать | `TestTransactionList_UserOnlyOwn` | 401 без токена |
| ST‑9 | Пользователь получает транзакцию по id | `GET /transactions/{id}` | Given аутентифицирован и владелец — When GET /transactions/{id} — Then 200 | Доступ только владельцу или admin | `TestTransactionGetByID_Forbidden` | 403 не владелец; 404 нет транзакции |
| ST‑10 | Пользователь создаёт или обновляет бюджет | `POST /budgets` | Given валидный payload — When POST /budgets — Then 200 и бюджет сохранён | Уникальность (user+month+category) | `TestBudgetUpsert_Success` | 422 невалидные данные |
| ST‑11 | Пользователь смотрит бюджеты | `GET /budgets` | Given аутентифицирован — When GET /budgets — Then 200 и только свои бюджеты | user только свои | `TestBudgetList_UserOnlyOwn` | 401 без токена |
| ST‑12 | Пользователь получает бюджет по id | `GET /budgets/{id}` | Given аутентифицирован и владелец — When GET /budgets/{id} — Then 200 | Доступ только владельцу или admin | `TestBudgetGetByID_Forbidden` | 403 не владелец; 404 нет бюджета |
| ST‑13 | Пользователь смотрит отчёты | `GET /reports` | Given аутентифицирован — When GET /reports — Then 200 и список отчётов | user только свои; admin может фильтровать | `TestReportList_UserOnlyOwn` | 401 без токена |
| ST‑14 | Пользователь получает отчёт по id | `GET /reports/{id}` | Given аутентифицирован и владелец — When GET /reports/{id} — Then 200 | Доступ только владельцу или admin | `TestReportGetByID_Forbidden` | 403 не владелец; 404 нет отчёта |
| ST‑15 | Воркер генерирует месячные отчёты | worker (`cmd/worker`) | Given сервис запущен — When тикер срабатывает — Then отчёты агрегированы и сохранены | upsert по (user, month) | (интеграционный тест) | ошибки БД → лог + graceful |
| ST‑16 | Сервис отвечает health‑check | `GET /health` | Given сервис запущен — When GET /health — Then 200 OK | Без аутентификации | `TestHealthHandler_OK` | — |

# Миграции

## 0001_users_transactions

### Description
Начальная схема пользователей и транзакций.

### Creates
- `users`
- `transactions`

### Tables

#### users
- `id` — PK
- `email` — уникальный email
- `password_hash` — хеш пароля
- `role` — роль пользователя
- `created_at`
- `updated_at`

#### transactions
- `id` — PK
- `user_id` — FK → `users(id)` (ON DELETE CASCADE)
- `type`
- `category`
- `amount_cents`
- `currency`
- `occurred_at`
- `note`
- `created_at`
- `updated_at`

### Indexes
- `idx_transactions_user_id`
- `idx_transactions_occurred_at`
- `idx_transactions_user_month`

### Rollback
Удаляет таблицы:
- `transactions`
- `users`

---

## 0002_budgets_reports

### Description
Схема бюджетов и агрегированных отчётов.

### Creates
- `budgets`
- `reports`

### Tables

#### budgets
- `id` — PK
- `user_id` — FK → `users(id)` (ON DELETE CASCADE)
- `month`
- `category`
- `limit_cents`
- `currency`
- `created_at`
- `updated_at`

Constraints / Indexes:
- уникальность `(user_id, month, category, currency)`
- `idx_budgets_user_id`

#### reports
- `id` — PK
- `user_id` — FK → `users(id)` (ON DELETE CASCADE)
- `month`
- `total_income_cents`
- `total_expense_cents`
- `expenses_by_category` (JSONB)
- `created_at`
- `updated_at`

Constraints / Indexes:
- уникальность `(user_id, month)`
- `idx_reports_user_id`

### Rollback
Удаляет таблицы:
- `reports`
- `budgets`
