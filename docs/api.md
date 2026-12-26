# Finance Analyzer API

В таблицах указаны пути внутри Go-сервиса. Для запросов через NGINX добавьте префикс `/api`. После входа передавайте `Authorization: Bearer <access_token>`. Для списков используйте `limit` от 1 до 100 и `offset` от 0.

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
