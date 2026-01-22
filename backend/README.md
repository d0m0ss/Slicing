# Slicing Backend

Веб-приложение для автоматического раскроя листового материала с расчетом стоимости.

## Содержание
- [Требования](#требования)
- [Быстрый старт](#быстрый-старт)
- [Конфигурация](#конфигурация)
- [Миграции БД](#миграции-бд)
- [API Документация](#api-документация)
- [Тесты](#тесты)
- [Что не реализовано](#что-не-реализовано)

## Требования
- Go 1.25+
- Docker & Docker Compose
- PostgreSQL 14+

## Быстрый старт

### С Docker Compose

1. Поднять БД:
```bash
docker compose up -d db
```

2. Запустить миграции:
```bash
docker compose run --rm migrate
```

3. Запустить сервис:
```bash
docker compose up -d --build backend
```

4. Swagger UI доступен по: http://localhost:8093/swagger/index.html

### Локально

1. Установить зависимости:
```bash
go mod download
```

2. Настроить переменные окружения (см. `env.example.local`)

3. Запустить миграции (через Docker или локально)

4. Запустить приложение:
```bash
go run ./cmd/app
```

## Конфигурация

Переменные окружения (см. `env.example.local`):

```ini
SERVER_HOST=0.0.0.0
SERVER_PORT=8093
DEBUG=True

DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=slicing
POSTGRES_PORT=5432
DB_HOST=localhost
DB_SCHEMA=slicing
LOG_LEVEL=debug
```

## Миграции БД

Миграции выполняются через контейнер `migrate`:

```bash
docker compose run --rm migrate
```

Схема БД включает таблицы:
- `materials` - материалы (акрил, кварц)
- `jobs` - задачи на раскрой
- `details` - детали для раскроя
- `sheets` - листы с размещением
- `placements` - размещения деталей на листах

## API Документация

Swagger UI доступен после запуска сервиса:
- http://localhost:8093/swagger/index.html

Основные endpoints:
- `GET /api/v1/materials` - список материалов
- `POST /api/v1/jobs` - создать задачу
- `POST /api/v1/jobs/{id}/run` - запустить расчет
- `GET /api/v1/jobs/{id}/result` - получить результат
- `POST /api/v1/jobs/{id}/cost` - рассчитать стоимость

## Тесты

Запуск unit тестов:
```bash
go test ./...
```

Тесты покрывают:
- Handlers (с моками usecases)
- UseCases (с моками repository)

## Что можно добавить

- Авторизация и аутентификация пользователей
- Повторное использование остатков материала 
- Ручное редактирование результата раскроя
- Асинхронная обработка задач (сейчас синхронная)
- Более сложные алгоритмы упаковки (сейчас жадный алгоритм)
- История задач и версионирование
- Экспорт результатов в различные форматы
