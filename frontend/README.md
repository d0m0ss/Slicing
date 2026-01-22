# Frontend для приложения раскроя листового материала

React приложение для визуализации и расчета раскроя листового материала.

## Технологии

- React 18+ с TypeScript
- Vite (для быстрой сборки)
- React Router (если нужна маршрутизация)
- Axios для HTTP запросов
- React Hook Form для форм
- Zod для валидации
- Tailwind CSS для стилей (или Material-UI/Ant Design)

## Быстрый старт

### Установка зависимостей

```bash
npm install
# или
yarn install
# или
pnpm install
```

### Запуск dev сервера

```bash
npm run dev
```

Приложение будет доступно на http://localhost:3000 (или другом порту, который укажет Vite)

### Сборка для production

```bash
npm run build
```

### Просмотр production сборки

```bash
npm run preview
```

## Структура проекта

```
frontend/
├── src/
│   ├── components/          # Переиспользуемые компоненты
│   │   ├── MaterialSelector/
│   │   ├── DetailForm/
│   │   ├── SettingsForm/
│   │   ├── LayoutVisualization/
│   │   └── CostModal/
│   ├── pages/               # Страницы
│   │   └── HomePage.tsx
│   ├── services/            # API клиент
│   │   └── api.ts
│   ├── types/               # TypeScript типы
│   │   └── index.ts
│   ├── hooks/               # Custom hooks
│   │   ├── useJob.ts
│   │   └── useMaterials.ts
│   ├── context/             # React Context для state
│   │   └── JobContext.tsx
│   └── utils/               # Утилиты
│       └── formatters.ts
├── public/
└── package.json
```

## API Endpoints

Backend API доступен на `http://localhost:8093/api/v1`:

- `GET /materials` - получить список материалов
- `POST /jobs` - создать задачу
- `POST /jobs/:id/run` - запустить расчет
- `GET /jobs/:id/result` - получить результат раскроя
- `POST /jobs/:id/cost` - рассчитать стоимость

## Переменные окружения

Создайте файл `.env`:

```env
VITE_API_BASE_URL=http://localhost:8093/api/v1
```

## Детальные требования

См. [FRONTEND_REQUIREMENTS.md](./FRONTEND_REQUIREMENTS.md)
