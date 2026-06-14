# Backend Service Template

Обезличенный шаблон backend-сервиса на Go. Демонстрирует архитектуру
**модульного монолита**, инфраструктурный слой и один сквозной эталонный домен.
По этому шаблону реализуются новые домены; в частности — домен уведомлений
(`notification`), который намеренно оставлен как нереализованный порт.

## Что внутри

| Домен | Роль | Статус |
|-------|------|--------|
| `auth` | Пользователи, роли, полномочия (role / permission / scope). | Реализован (опорный). |
| `audit` | Журнал событий: доменные/пользовательские/системные. Получатель событий. | Реализован (опорный). |
| `runtime` | Инфраструктура: transactional **outbox**, idempotency, реестр запусков джоб. | Реализован (опорный). |
| `example` | **Эталонный бизнес-домен** (сущность `Item`) через все слои. Образец для копирования. | Реализован (эталон). |
| `notification` | Доставка уведомлений. Только **порт** (контракт), реализация — задача разработчика. | Не реализован. |

Полный обзор и схема междоменной коммуникации — в
[`docs/domains-overview.md`](docs/domains-overview.md).

## Архитектура

Слои и зависимости (`handler → service → repository`, исходящие — через outbound):

```
internal/
├─ infrastructure/        инфраструктура (HTTP, БД/транзакции, observability, security, validate)
│  └─ integration/
│     ├─ inbound/http/     router, middleware, handlers, dto, response
│     └─ outbound/         междоменный хаб: domains/<domain>/{iface,client,init,dto}
├─ service/<domain>/       бизнес-логика (iface, service, process.go)
├─ repository/<domain>/    доступ к данным (iface, entity, query, repository)
├─ mappers/<domain>/       entity ↔ DTO
├─ adapters/<domain>/      обёртки исходящих вызовов в другие домены
├─ constants/business/<domain>/  enums, коды ошибок, сообщения
├─ jobs/                   каркас фоновых джоб + domains/template (эталонная джоба)
└─ bootstrap/              загрузка конфигурации
cmd/
├─ runtime/                HTTP-сервер
├─ initializer/            миграции
└─ jobs/template/          эталонная dispatch-джоба
migrations/<domain>/       SQL-миграции (goose)
```

**Междоменная коммуникация** — late-binding ports & adapters: домен публикует
себя через `clients.<Domain>().BindDomain(...)` в `internal/service/init.go`, а
вызывающий домен обращается к нему только через `clients.<Domain>()`. Прямых
импортов между доменами нет. Надёжная асинхронная доставка — через `runtime.outbox`.

## Как добавить новый домен

Скопируйте структуру эталонного домена `example` и переименуйте сущность:

1. `repository/<domain>/<entity>/` — entity, iface, query, repository.
2. `service/<domain>/` — init.go + `<entity>/{iface,service,process}`.
3. `mappers/<domain>/`, `adapters/<domain>/`, `constants/business/<domain>/`.
4. `infrastructure/integration/inbound/http/` — handlers, routes, dto.
5. `infrastructure/integration/outbound/domains/<domain>/` — внешний контракт домена.
6. `migrations/<domain>/` — схема и таблицы.
7. Зарегистрируйте домен в контейнерах (`repository/init.go`, `service/init.go`,
   `outbound/domains/init.go`, `routes/router.go`, `handlers/api/v1/init.go`).

Подробности и чему учит пример — в
[`docs/specifications/example/index.md`](docs/specifications/example/index.md).

## Задача: домен notification

Реализовать домен уведомлений, закрыв порт
`internal/infrastructure/integration/outbound/domains/notification` (метод
`Notify`), и связать его через `clients.Notification().BindDomain(...)`. Каркас
доставки (чтение outbox, ретраи, метрики) уже есть в джобе `template`. ТЗ —
[`docs/specifications/notification-domain-task.md`](docs/specifications/notification-domain-task.md).

## Команды

```bash
make build           # сборка бинарей (api, initializer, template)
make swagger         # регенерация OpenAPI из аннотаций (swag)
go build ./...       # компиляция
go vet ./...         # статический анализ + компиляция тестов
go test ./...        # тесты
go run cmd/initializer/main.go   # применить миграции (каталог migrations/ в шаблоне пуст — схему пишет разработчик)
go run cmd/runtime/main.go       # запустить HTTP-сервер
go run cmd/jobs/template/main.go # запустить эталонную джобу
```

Локальный стенд и переменные окружения — `.env.example` и
[`docs/technical/local-stack.md`](docs/technical/local-stack.md).
Документация — `mkdocs serve` (см. `mkdocs.yml`).

## Стек

Go · chi (HTTP) · pgx/pgxpool (PostgreSQL) · goose (миграции) ·
go-playground/validator · OpenTelemetry + Prometheus · swaggo/swag (OpenAPI) · zap.
