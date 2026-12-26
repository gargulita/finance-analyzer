# Finance Analyzer

[![Test and deploy](https://github.com/gargulita/finance-analyzer/actions/workflows/release.yml/badge.svg)](https://github.com/gargulita/finance-analyzer/actions/workflows/release.yml)
[![iOS Simulator](https://github.com/gargulita/finance-analyzer/actions/workflows/ios.yml/badge.svg)](https://github.com/gargulita/finance-analyzer/actions/workflows/ios.yml)

[Отчёт со скриншотами](REPORT.md) · [Скачать PDF](docs/Finance-Analyzer-DevOps.pdf) · [REST API и схема данных](docs/api.md) · [Результаты CI/CD](https://github.com/gargulita/finance-analyzer/actions)

Finance Analyzer помогает вести личный бюджет. Веб-клиент и приложение для iOS обращаются к одному API на Go. Пользователь записывает доходы и расходы, устанавливает лимиты категорий и смотрит, сколько осталось за месяц. Фоновый процесс сохраняет ежемесячную сводку в PostgreSQL.

![Обзор финансов за месяц](docs/screens/dashboard.png)

## Быстрый запуск

Нужны Git и Docker с Compose v2 в режиме Linux-контейнеров. Команды выполняются из корня проекта.

```sh
git clone https://github.com/gargulita/finance-analyzer.git
cd finance-analyzer
docker compose up -d --build
docker compose ps -a
```

Откройте [веб-приложение](http://127.0.0.1:18080) и выберите **Открыть демо с примерами**. Создаётся новый тестовый пользователь с 12 операциями и четырьмя лимитами. У демо случайный пароль, сессия хранится во вкладке. Для повторного входа зарегистрируйте свой аккаунт с паролем от восьми символов.

1. В «Обзоре» сравните доходы, расходы и долю накоплений. Итоги относятся к выбранному месяцу в UTC. Веб-клиент и фоновый отчёт учитывают рубли.
2. В «Операциях» введите «продукты» и выберите «Расходы». Список и итог пересчитаются.
3. В «Бюджетах» выберите лимит, чтобы изменить его. В демо для «Досуга» свободно 750 ₽. Расход 800 ₽ будет отклонён, 700 ₽ пройдёт.
4. В «Отчётах» нажмите «Обновить» после следующего цикла воркера. Он обрабатывает текущий месяц при старте и раз в минуту в Compose, каждые 30 секунд в Kubernetes.

[Проверка API](http://127.0.0.1:18080/api/health) возвращает статус, версию и время. В норме `migrate` завершается с кодом 0, остальные четыре сервиса остаются запущенными. `docker compose down` останавливает стенд с сохранением тома. Для другого порта задайте `WEB_PORT` в локальном `.env`.

## Архитектура

```mermaid
flowchart LR
  Browser[Браузер] -->|HTML, CSS, JS| Web[NGINX]
  Browser -->|/api/| Web
  iOS[SwiftUI и UIKit] -->|/api/| Web
  Web -->|HTTP| API[Go API]
  API -->|SQL| DB[(PostgreSQL)]
  Migrate[Миграции] --> DB
  Worker[Воркер отчётов] --> DB
  Grafana --> Prometheus
  Prometheus --> KSM[kube-state-metrics]
  Prometheus --> NE[node-exporter на двух узлах]
```

| Каталог | Назначение |
|---|---|
| [web](web) | Отдельный образ NGINX. Раздаёт HTML, CSS и модули JavaScript. Проксирует `/api/` в `api:8080` со снятием префикса. |
| [ios](ios) | Нативный клиент. Вход и регистрация, операции, бюджеты, отчёты, профиль. |
| [cmd](cmd), [internal](internal) | Go, chi, GORM, pgx, JWT, bcrypt, zap. Обработчики HTTP вызывают сервисы с проверкой ролей, сервисы обращаются к репозиториям. |
| [migrations](migrations) | Версии SQL для пользователей, операций, бюджетов и отчётов. Один образ Go содержит API, воркер и утилиту миграций. |
| [infra](infra), [k8s](k8s) | Terraform создаёт кластер kind. Манифесты описывают сервисы, приложения, хранилище, миграции и мониторинг. |
| [monitoring](monitoring) | Источник данных и дашборд Grafana, конфигурация Prometheus, правила оповещений. |
| [scripts](scripts), [.github/workflows](.github/workflows) | Сборка, загрузка образов, развёртывание и сквозные проверки. |

Суммы хранятся целыми числами в минимальных единицах валюты. Лимит уникален для пользователя, месяца, категории и валюты. Для роли `user` доступ ограничен собственными данными. `analyst` также читает чужие отчёты, `admin` управляет ролями и может обращаться к данным других пользователей. Подробности в [справочнике](docs/api.md).

## iOS

На Mac с Xcode 26 и SDK iOS 26.2 или новее запустите Compose, откройте [FinanceAnalyzerIOS.xcodeproj](ios/FinanceAnalyzerIOS.xcodeproj), выберите схему `FinanceAnalyzerIOS` и симулятор. Для симулятора на том же Mac адрес по умолчанию — `http://127.0.0.1:18080/api`. Для Kubernetes на том же Mac укажите `FINANCE_API_URL=http://127.0.0.1:18081/api` в **Edit Scheme → Run → Arguments → Environment Variables**. На физическом устройстве нужен доступный с него сервер. Loopback указывает на само устройство.

Сборка без подписи в [отдельном workflow](.github/workflows/ios.yml) проверяет компиляцию. Для запуска iOS-интерфейса нужен симулятор или устройство.

## Kubernetes и Terraform

Стенд рассчитан на Linux-контейнеры `amd64`. Проверенные зависимости — Docker 28 с API 1.48 или новее, kind 0.27.0, kubectl 1.32, Terraform 1.10.5, Python 3.10+, Node.js 22+ и Go 1.25. Они должны быть в PATH. Скрипты Python используют стандартную библиотеку. Нужен доступ к реестрам образов и модулей. Используйте отдельное имя кластера `finance` и свободные локальные порты из таблицы.

```sh
terraform -chdir=infra init
terraform -chdir=infra validate
terraform -chdir=infra apply
kubectl --kubeconfig infra/.kubeconfig get nodes
python scripts/images.py
python scripts/pipeline.py
python scripts/deploy.py --monitoring
```

На Linux можно использовать `python3`. При первом `apply` проверьте план и введите `yes`. Кластер содержит два узла в Docker на одном хосте. Команда `images.py` предварительно загружает PostgreSQL и компоненты мониторинга через Docker. Она полезна при нестабильном доступе к реестрам из kind. Пайплайн повторяет `apply`, собирает два образа, загружает их в containerd рабочего узла и ждёт завершения миграции. Версия равна первым 12 символам SHA текущего коммита. Запускайте из чистой копии Git. Повторный запуск мониторинга перечитывает конфигурацию и перезапускает Grafana и Prometheus.

| Адрес на машине запуска | Сервис |
|---|---|
| [127.0.0.1:18080](http://127.0.0.1:18080) | Compose, отдельная БД |
| [127.0.0.1:18081](http://127.0.0.1:18081) | Kubernetes, NGINX и [API](http://127.0.0.1:18081/api/health) |
| [127.0.0.1:13000](http://127.0.0.1:13000/d/finance/finance?orgId=1&from=now-15m&to=now) | Grafana, дашборд Finance Analyzer в режиме просмотра |
| [127.0.0.1:19090](http://127.0.0.1:19090/alerts) | Prometheus, [цели сбора](http://127.0.0.1:19090/targets) и оповещения |

```sh
kubectl --kubeconfig infra/.kubeconfig -n finance get pods,svc,pvc
kubectl --kubeconfig infra/.kubeconfig -n finance get jobs
kubectl --kubeconfig infra/.kubeconfig -n finance rollout status deployment/web
kubectl --kubeconfig infra/.kubeconfig -n finance exec deploy/worker -- tail /app/logs/app.json
```

После старта подождите минуту для накопления метрик. Статус `Completed` у задания миграции означает успех. Если узлы уже существуют, используйте их текущие `infra/.kubeconfig` и Terraform state. Terraform отслеживает хеш конфигурации kind, доступность узлов проверяет `kubectl`. Изменение `infra/kind.yaml` может привести к замене всего кластера. `terraform -chdir=infra destroy` удаляет кластер вместе с локальными данными PostgreSQL. Сохраните нужные данные до удаления.

## CI/CD и повторение обновления

[GitHub Actions](.github/workflows/release.yml) запускается при изменении серверного кода, веб-клиента и инфраструктуры в `main`, а также вручную. На Linux-раннере создаётся временный двухузловой кластер. В нём выполняются тесты, сборка, миграции, развёртывание и проверка HTTP через NGINX. Изменения только документации пропускают этот workflow. Для iOS предусмотрена отдельная сборка.

Для автоматической выкладки в **постоянный локальный кластер** откройте терминал в уже развёрнутой рабочей копии до изменения кода.

```sh
python scripts/pipeline.py --watch
```

В другом терминале той же копии закоммитьте изменение и сделайте `git push origin main`. Наблюдатель проверяет локальные Git-ссылки каждые 4 секунды. При совпадении нового `origin/main` с `HEAD` в чистой ветке `main` он запускает проверки и выкладку. В этом режиме изменение плана Terraform прерывает релиз. Флаг `--once` вместе с `--watch` завершает процесс после одного обновления. Без наблюдателя локальная выкладка выполняется командой `python scripts/pipeline.py`. Пайплайны GitHub и компьютера независимы, доступ к локальному Kubernetes в GitHub не передаётся.

### Проверки по отдельности

```sh
go test ./...
go vet ./...
node --test web/test.mjs
python scripts/smoke.py http://127.0.0.1:18080
python scripts/smoke.py http://127.0.0.1:18081
```

Сквозной тест создаёт изолированного пользователя и одну операцию. Повторная трата сверх бюджета должна дать `409 BUDGET_EXCEEDED`. Для диагностики проверьте `docker compose logs migrate` или события `kubectl --kubeconfig infra/.kubeconfig -n finance get events --sort-by=.lastTimestamp`.

## Границы учебного стенда

Порты привязаны к loopback. Параметры Compose предназначены для локальных примеров. Через `.env` можно задать `JWT_SECRET`, `POSTGRES_PASSWORD` (строка без специальных символов URL), `ADMIN_SEED_PASSWORD` и `WEB_PORT` до первого запуска. По умолчанию автоматическое создание администратора выключено. Для Kubernetes скрипт генерирует случайные пароли и JWT-ключ при первом запуске. Файлы состояния и секреты исключены из Git.

Данные PostgreSQL сохраняются в томе Compose или PVC на рабочем узле. У мониторинга временное хранилище. Два узла kind делят ядро и диск Docker, поэтому их показатели памяти и диска могут совпадать. Используйте демонстрационные данные. Для размещения в интернете потребуются HTTPS, управление доступом, резервное копирование и отдельная настройка хранения секретов.
