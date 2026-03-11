# Task System Service

## Архитектурные принципы

- **Чистая архитектура (Clean Architecture)**: проект разделён на слои domain, application/usecases, adapters (primary/secondary), что обеспечивает слабую связанность и высокую тестируемость.
- **Domain-Driven Design (DDD)**: бизнес-логика инкапсулирована в доменных сущностях и value objects, ошибки типизированы через domain errors.
- **Порты и адаптеры**: взаимодействие с инфраструктурой (БД, кэш, авторизация) реализовано через интерфейсы, что облегчает подмену реализаций и написание тестов.
- **Миграции и инфраструктура как код**: миграции хранятся в git, инфраструктура разворачивается через Docker Compose, все параметры конфигурируются через переменные окружения.
- **Современные практики Go**: строгая обработка ошибок, покрытие тестами, линтеры, автогенерация кода (sqlc, ogen), использование UUID, JWT-аутентификация, rate limiting, graceful shutdown.

## Запуск проекта

### Требования
- Docker и Docker Compose
- make

### Быстрый старт

1. Склонируйте репозиторий и перейдите в директорию проекта:
   ```sh
   git clone <repo_url>
   cd user_project
   ```
2. Соберите и запустите сервисы (Go-приложение, MySQL, Redis, миграции):
   ```sh
   make docker-rebuild
   # или поэтапно:
   make docker-build
   make docker-up
   ```
3. После запуска сервис будет доступен на `http://localhost:8080`.

### Остановка и очистка

- Остановить сервисы:
  ```sh
  make docker-down
  ```
- Полностью удалить контейнеры и данные:
  ```sh
  make docker-down-force
  ```

## Тестирование

- Запуск интеграционных тестов:
  ```sh
  make test-integration
  ```
- Запуск всех тестов (юнит + интеграционные):
  ```sh
  make test-all
  ```

## Основные компоненты

- `internal/app/domain` — бизнес-логика, сущности, value objects, ошибки
- `internal/app/application/usecases` — сценарии использования (use cases), интерфейсы портов
- `internal/app/adapters/secondary/mysql` — реализация портов для MySQL
- `internal/app/adapters/secondary/redis` — реализация кэша и rate limiter
- `internal/app/adapters/primary/http` — HTTP API, middleware, обработчики
- `migrations/` — миграции схемы БД
- `specs/openapi.yaml` — OpenAPI-спецификация API
- `tests/` — интеграционные тесты с использованием testcontainers

## Примеры API

- OpenAPI спецификация: `specs/openapi.yaml`
- Примеры запросов можно посмотреть в интеграционных тестах: `tests/integration_test.go`

## Переменные окружения (основные)

- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` — параметры подключения к MySQL
- `REDIS_ADDR` — адрес Redis

## CI/CD и поддержка

- Линтинг: `make lint`, автофиксы: `make lint-fix`
- Генерация кода: `make gen`
- Форматирование SQL: `make format_sql`

## Особенности

- Все идентификаторы — UUID (VARCHAR(36))
- Поддержка пагинации, фильтрации, аудита изменений
- JWT-аутентификация, rate limiting, централизованная обработка ошибок
- Готовность к масштабированию и расширению функционала

---

Для подробностей см. комментарии в коде и OpenAPI-спецификацию.
