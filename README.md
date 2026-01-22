# Slicing

Веб-приложение для автоматического раскроя листового материала с расчетом стоимости.

## Описание

Приложение позволяет:
- Выбирать материал из списка (акрил, кварц A, кварц B)
- Задавать детали для раскроя (длина, ширина, количество)
- Настраивать параметры резки (ширина реза, скорость, разрешение поворота)
- Автоматически рассчитывать оптимальный раскрой
- Визуализировать размещение деталей на листах
- Рассчитывать стоимость с фиксированной наценкой 30%

## Технологии

### Backend
- Go 1.25+ (Gin framework)
- PostgreSQL 14+
- Docker & Docker Compose

### Frontend
- React 18+ (TypeScript)
- Vite
- Tailwind CSS
- Axios

## Структура проекта

```
Slicing/
├── backend/          # Go backend API
│   ├── cmd/app/      # Точка входа
│   ├── internal/
│   │   ├── app/
│   │   │   ├── entities/      # Сущности
│   │   │   ├── usecases/      # Бизнес-логика
│   │   │   ├── interfaces/    # HTTP handlers
│   │   │   └── infra/         # Репозитории, миграции
│   │   └── config/            # Конфигурация
│   └── docs/                   # Swagger документация
├── frontend/         # React frontend
│   ├── src/
│   │   ├── components/        # React компоненты
│   │   ├── context/           # State management
│   │   ├── services/          # API клиент
│   │   └── types/             # TypeScript типы
│   └── public/
└── docker-compose.yml          # Production setup
└── docker-compose.dev.yml      # Development setup
```

## Быстрый старт

### Требования
- Docker & Docker Compose
- Node.js 20+ (для локальной разработки frontend)

### Запуск всего стека

1. Создание .env:
```bash
cp .env.example .env
```

2. Запустить все сервисы:
```bash
docker compose -f docker-compose.dev.yml up --build
```

3. Открыть в браузере:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8093
- Swagger UI: http://localhost:8093/swagger/index.html

### Раздельный запуск

#### Backend
```bash
cd backend
docker compose up -d db
docker compose run --rm migrate
docker compose up -d --build backend
```

#### Frontend
```bash
cd frontend
npm install
npm run dev
```

## Конфигурация

### Backend
См. `backend/env.example.local` для переменных окружения.

### Frontend
См. `frontend/env.example` для переменных окружения.

## API

Основные endpoints:
- `GET /api/v1/materials` - список материалов
- `POST /api/v1/jobs` - создать задачу на раскрой
- `POST /api/v1/jobs/{id}/run` - запустить расчет раскроя
- `GET /api/v1/jobs/{id}/result` - получить результат раскроя
- `POST /api/v1/jobs/{id}/cost` - рассчитать стоимость

Полная документация доступна в Swagger UI после запуска backend.

## Материалы

Поддерживаемые материалы:
- **Акрил**: 3680×760×12мм, длины кратные 920мм
- **Кварц A**: 3200×1600×20мм, высота кратна 800мм
- **Кварц B**: 3000×1400×20мм, высота кратна 700мм

## Алгоритм раскроя

Используется жадный алгоритм (shelf/strip packing):
1. Квантизация размеров деталей по правилам материала
2. Сортировка деталей по размеру (по убыванию)
3. Размещение деталей на листах с учетом ширины реза (kerf)
4. Оптимизация ориентации при разрешенном повороте

## Расчет стоимости

Формула: `round((material_cost + cutting_cost + labor_cost) * 1.30)`

Где:
- `material_cost` = количество листов × цена за лист
- `cutting_cost` = время резки × стоимость резки за минуту
- `labor_cost` = фиксированная стоимость за задачу
- Наценка = 30%

## Тесты

### Backend
```bash
cd backend
go test ./...
```

### Frontend
```bash
cd frontend
npm test
```

## Что можно добавить

- Авторизация пользователей
- Добавление других материалов
- Повторное использование остатков материала
- Ручное редактирование результата
- Асинхронная обработка задач
- Продвинутые алгоритмы упаковки (например используя Google OR-Tools CP-SAT)
- Экспорт в различные форматы

## Разработка

### Backend
- Архитектура: Clean Architecture (handlers → usecases → repositories)
- Тесты: unit тесты с моками (gomock)
- Документация: Swagger/OpenAPI

### Frontend
- State management: React Context + useReducer
- Формы: React Hook Form + Zod validation
- Стили: Tailwind CSS

## Контакты
Почта : domo.vasilyuk@gmail.com
telegram: @d0m0ss
