# Настройка переменных окружения

## Структура .env файлов

В проекте используется несколько `.env` файлов для разных сценариев:

### 1. Корневой `.env` (для Docker Compose)

**Файл:** `.env` в корне проекта  
**Использование:** Docker Compose использует эти переменные для всех сервисов

**Создание:**
```bash
cp .env.example .env
```

**Содержимое:**
```env
# Database
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=slicing
DB_PORT=5432

# Backend
BACKEND_PORT=8093
DEBUG=True
CORS_ORIGINS=http://localhost:3000,http://localhost:3001

# Frontend
FRONTEND_PORT=3000
```

**Важно:** Этот файл используется docker-compose.yml для всех сервисов.

---

### 2. Backend `.env` (для локальной разработки)

**Файл:** `backend/.env`  
**Использование:** Только при локальном запуске backend без Docker (`go run ./cmd/app`)

**Создание:**
```bash
cp .env.example backend/.env
```

**Когда нужен:**
- Запускаете backend локально (без Docker)
- Backend читает переменные из `.env` файла через `godotenv`

**Содержимое:** См. `.env.example`

---

### 3. Frontend `.env` (для локальной разработки)

**Файл:** `frontend/.env` или `frontend/.env.local`  
**Использование:** Только при локальном запуске frontend без Docker (`npm run dev`)

**Создание:**
```bash
cp frontend/.env.example frontend/.env
```

**Когда нужен:**
- Запускаете frontend локально через Vite dev server
- Vite использует переменные с префиксом `VITE_`

**Содержимое:**
```env
VITE_API_BASE_URL=http://localhost:8093/api/v1
```

**Важно:** 
- В Docker окружении этот файл НЕ нужен (nginx проксирует `/api` на backend)
- Переменные должны начинаться с `VITE_` чтобы быть доступными в коде

---

## Сценарии использования

### Сценарий 1: Полный запуск через Docker (рекомендуется)

```bash
# 1. Создать .env в корне
cp .env.example .env

# 2. Запустить все сервисы
docker-compose up -d --build
```

**Что происходит:**
- Docker Compose читает `.env` из корня
- Переменные передаются в контейнеры через `environment:` секции
- Frontend не нужен `.env` (nginx проксирует API)

---

### Сценарий 2: Локальная разработка (без Docker)

#### Backend локально:
```bash
# 1. Создать backend/.env
cp backend/.env.example backend/.env

# 2. Запустить PostgreSQL (через Docker или локально)
docker-compose up -d db

# 3. Запустить миграции
docker-compose run --rm migrate

# 4. Запустить backend
cd backend
go run ./cmd/app
```

#### Frontend локально:
```bash
# 1. Создать frontend/.env
cp frontend/.env.example frontend/.env

# 2. Запустить frontend
cd frontend
npm install
npm run dev
```

**Важно:** 
- Backend должен быть доступен на `http://localhost:8093`
- Frontend будет на `http://localhost:3000` (или другой порт от Vite)

---

### Сценарий 3: Смешанный (Backend в Docker, Frontend локально)

```bash
# 1. Создать .env в корне для Docker
cp .env.example .env

# 2. Запустить только backend и БД
docker-compose up -d db migrate backend

# 3. Создать frontend/.env
cp frontend/.env.example frontend/.env

# 4. Запустить frontend локально
cd frontend
npm run dev
```

---

## Переменные окружения в Docker

### Как Docker Compose использует переменные:

1. **Чтение из `.env`:** Docker Compose автоматически читает `.env` из текущей директории
2. **Подстановка:** Используется синтаксис `${VAR:-default}` для значений по умолчанию
3. **Передача в контейнеры:** Через секцию `environment:` в docker-compose.yml

### Пример из docker-compose.yml:

```yaml
environment:
  - DB_USER=${DB_USER:-postgres}  # Берет из .env или использует 'postgres'
  - DB_PASSWORD=${DB_PASSWORD:-postgres}
```

---


## Troubleshooting

### Проблема: Frontend не может подключиться к API

**Решение:**
1. Проверьте `VITE_API_BASE_URL` в `frontend/.env`
2. Убедитесь, что backend запущен и доступен
3. Проверьте CORS настройки в backend

### Проблема: Docker Compose не видит переменные

**Решение:**
1. Убедитесь, что `.env` находится в корне проекта (рядом с docker-compose.yml)
2. Проверьте синтаксис: `VAR=value` (без пробелов вокруг `=`)
3. Перезапустите: `docker-compose down && docker-compose up`

### Проблема: Backend не подключается к БД

**Решение:**
1. Проверьте переменные `DB_*` в `.env`
2. Убедитесь, что сервис `db` запущен: `docker-compose ps`
3. Проверьте логи: `docker-compose logs db`
