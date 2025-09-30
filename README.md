# Event Processing System

Система обработки событий с маршрутизацией, поиском и API для управления клиентами, салонами и мастерами.

## 🎯 Основные возможности

- **Event Processing System** - обработка событий по сущностям (client, order, visit) с типами (created, updated, deleted)
- **Search API** - поиск салонов и мастеров
- **Client API** - получение информации о клиентах с историей событий и сотрудниками

## 🏗️ Архитектура

Проект реализован согласно принципам Clean Architecture:

- `cmd/app/` - точка входа приложения
- `internal/models/` - модели данных
- `internal/service/` - бизнес-логика (обработчики событий, сервисы)
- `internal/repository/` - слой доступа к данным
- `internal/transport/` - HTTP обработчики
- `internal/router/` - роутер событий
- `pkg/` - переиспользуемые пакеты (конфигурация, БД, утилиты)
- `migrations/` - SQL миграции для PostgreSQL

## 🛠️ Технологии

- **Go 1.24+**
- **PostgreSQL 15** - основная БД
- **gorilla/mux** - HTTP роутинг
- **pgx/v5** - PostgreSQL драйвер
- **logrus** - структурированное логирование
- **validator/v10** - валидация данных
- **Docker & Docker Compose** - контейнеризация

## 🚀 Быстрый старт

### Вариант 1: Docker Compose (рекомендуется)

```bash
# Клонировать репозиторий
cd /path/to/project

# Запустить все сервисы (БД + приложение)
docker-compose up -d

# Просмотр логов
docker-compose logs -f app

# Приложение доступно на http://localhost:8080
# pgAdmin доступен на http://localhost:5050 (admin@example.com / admin)
```

### Вариант 2: Локальная разработка

```bash
# 1. Запустить только PostgreSQL через Docker
docker-compose up -d postgres

# 2. Установить зависимости
go mod download

# 3. Установить переменные окружения
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=eventuser
export DB_PASSWORD=eventpass
export DB_NAME=eventdb
export APP_PORT=8080

# 4. Запустить приложение
go run cmd/app/main.go

# Или собрать и запустить
go build -o server cmd/app/main.go
./server
```

## 📋 API Endpoints

### Event Processing API

**POST /api/events** - Создание события

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "entity": "client",
    "event": "created",
    "payload": {
      "id": "123",
      "name": "Test Client",
      "email": "test@example.com"
    }
  }'
```

**Ответ:**

```json
{
  "status": "success",
  "message": "Event processed successfully",
  "event_key": "client:created"
}
```

**Поддерживаемые комбинации:**

- `client:created`, `client:updated`, `client:deleted`
- `order:created`, `order:updated`, `order:deleted`
- `visit:created`, `visit:updated`, `visit:deleted`

### Search API

**GET /api/search?q={query}** - Поиск салонов и мастеров

```bash
# Поиск по слову "мель"
curl http://localhost:8080/api/search?q=мель
```

**Ответ:**

```json
{
  "query": "мель",
  "results": [
    {
      "type": "salon",
      "id": 1,
      "name": "Барбершоп МужикиPRO",
      "address": "Мельникова, 38",
      "city": "Екатеринбург",
      "masters": [
        {
          "id": 101,
          "full_name": "Дмитрий Голубев",
          "specialization": "ТОП-мастер"
        }
      ]
    }
  ]
}
```

### Client API

**GET /api/clients/{client_id}** - Получить детали клиента с событиями

```bash
curl http://localhost:8080/api/clients/824716
```

**Ответ:**

```json
{
  "client": {
    "id": 824716,
    "city": "Екатеринбург",
    "owners": [
      {
        "id": 101,
        "name": "Иван Иванов",
        "avatar_url": "https://example.com/avatar/ivan.jpg"
      }
    ],
    "curator": {
      "id": 103,
      "name": "Дмитрий Васильев",
      "avatar_url": "https://example.com/avatar/dmitry.jpg"
    },
    "manager": {
      "id": 103,
      "name": "Дмитрий Васильев",
      "avatar_url": "https://example.com/avatar/dmitry.jpg"
    },
    "full_address": "Екатеринбург, ул. Мельникова, 38",
    "short_address": "Мельникова, 38",
    "chairs_count": 4
  },
  "events": [
    {
      "id": 1,
      "created_at": "2025-04-04T18:30:00Z",
      "created_by": {
        "id": 101,
        "name": "Иван Иванов",
        "avatar_url": "https://example.com/avatar/ivan.jpg"
      },
      "title": "Изменено количество кресел",
      "comment": "Тут указываем часть комментария, если он есть",
      "changes": "3 → 4"
    }
  ]
}
```

**GET /api/clients/{client_id}/employees** - Получить сотрудников клиента

```bash
curl http://localhost:8080/api/clients/824716/employees
```

**Ответ:**

```json
[
  {
    "id": 104,
    "name": "Анна Сидорова",
    "avatar_url": "https://example.com/avatar/anna.jpg"
  },
  {
    "id": 105,
    "name": "Пётр Петров",
    "avatar_url": "https://example.com/avatar/petr.jpg"
  }
]
```

## 🗄️ База данных

### Структура таблиц

- `salons` - салоны
- `masters` - мастера (с привязкой к салонам)
- `users` - пользователи (кураторы, менеджеры, владельцы)
- `clients` - клиенты (компании)
- `client_owners` - связь клиентов и владельцев (many-to-many)
- `events` - события клиентов
- `employees` - сотрудники клиентов
- `orders` - заказы
- `visits` - визиты

### Миграции

Миграции автоматически применяются при старте контейнера PostgreSQL:

- `migrations/001_init.sql` - создание схемы БД
- `migrations/002_seed_data.sql` - тестовые данные (салоны МужикиPRO в Екатеринбурге)

Для ручного применения:

```bash
# Подключиться к БД внутри контейнера
docker-compose exec postgres psql -U eventuser -d eventdb

# Или выполнить миграцию
docker-compose exec postgres psql -U eventuser -d eventdb -f /docker-entrypoint-initdb.d/001_init.sql
```

## 🔧 Конфигурация

Конфигурация через переменные окружения (см. `.env.example`):

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=eventuser
DB_PASSWORD=eventpass
DB_NAME=eventdb

# Application
APP_PORT=8080
```

## 🐳 Docker команды

```bash
# Запуск всех сервисов
docker-compose up -d

# Просмотр логов приложения
docker-compose logs -f app

# Просмотр логов PostgreSQL
docker-compose logs -f postgres

# Остановка сервисов
docker-compose down

# Пересборка приложения после изменений
docker-compose up -d --build app

# Полная очистка (включая volumes)
docker-compose down -v
```

## 📦 Структура проекта

```
.
├── cmd/
│   └── app/
│       └── main.go                 # Точка входа
├── internal/
│   ├── models/                     # Модели данных
│   │   ├── event.go
│   │   ├── client.go
│   │   ├── order.go
│   │   ├── visit.go
│   │   ├── salon.go
│   │   └── master.go
│   ├── router/
│   │   └── router.go               # Маршрутизация событий
│   ├── service/                    # Бизнес-логика
│   │   ├── handler.go              # EventHandler интерфейс
│   │   ├── client/                 # Обработчики событий клиента
│   │   ├── order/                  # Обработчики событий заказа
│   │   ├── visit/                  # Обработчики событий визита
│   │   ├── search/                 # Сервис поиска
│   │   └── clientservice/          # Сервис клиентов
│   ├── repository/                 # Слой данных
│   │   ├── client_repository.go
│   │   ├── salon_repository.go
│   │   ├── master_repository.go
│   │   └── event_repository.go
│   └── transport/                  # HTTP обработчики
│       ├── event_handler.go
│       ├── search_handler.go
│       └── client_handler.go
├── pkg/
│   ├── config/
│   │   └── config.go               # Конфигурация
│   ├── database/
│   │   └── postgres.go             # Подключение к БД
│   └── utils/
│       ├── logger/
│       │   └── logger.go
│       └── validator/
│           └── validator.go
├── migrations/
│   ├── 001_init.sql                # Схема БД
│   └── 002_seed_data.sql           # Тестовые данные
├── Dockerfile                       # Multi-stage build
├── docker-compose.yml               # Оркестрация контейнеров
├── .dockerignore
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

## 🧪 Тестирование API

Для удобства есть подробное руководство по тестированию с коллекцией Postman: [Postman Testing Guide](postman/TESTING_GUIDE.md)

### Создание события клиента

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "entity": "client",
    "event": "created",
    "payload": {
      "id": "999",
      "name": "Новый Салон",
      "email": "new@salon.com"
    }
  }'
```

### Поиск салонов

```bash
# По адресу
curl "http://localhost:8080/api/search?q=Мельникова"

# По названию
curl "http://localhost:8080/api/search?q=МужикиPRO"

# По городу
curl "http://localhost:8080/api/search?q=Екатеринбург"
```

### Поиск мастеров

```bash
# По имени
curl "http://localhost:8080/api/search?q=Дмитрий"

# По специализации
curl "http://localhost:8080/api/search?q=Барбер"
```

### Получение данных клиента

```bash
# Детали клиента с событиями
curl http://localhost:8080/api/clients/824716

# Сотрудники клиента
curl http://localhost:8080/api/clients/824716/employees
```

## 🔍 Особенности реализации

1. **Event-Driven Architecture** - система обработки событий с динамической регистрацией обработчиков
2. **Clean Architecture** - разделение на слои (models, service, repository, transport)
3. **Repository Pattern** - абстракция доступа к данным
4. **Dependency Injection** - внедрение зависимостей через конструкторы
5. **Structured Logging** - JSON логирование через logrus
6. **Валидация** - автоматическая валидация входных данных
7. **Индексы БД** - оптимизация поиска через `LOWER()` индексы
8. **Health Checks** - проверка готовности БД в Docker Compose

## 📝 Примечания

- По умолчанию БД заполняется тестовыми данными (салоны МужикиPRO)
- Поиск работает без учета регистра (case-insensitive)
- API возвращает JSON
- Логи в формате JSON для удобной интеграции с системами мониторинга
