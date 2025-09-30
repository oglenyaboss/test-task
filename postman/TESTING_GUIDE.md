# Тестирование Event Processing System с Postman

## 📥 Импорт коллекции

### Вариант 1: Импорт из файла

1. Откройте Postman
2. Нажмите **Import** (кнопка в левом верхнем углу)
3. Перетащите файлы или выберите:
   - `postman/Event-Processing-System-API.postman_collection.json`
   - `postman/Event-Processing-Local.postman_environment.json`
4. Нажмите **Import**

### Вариант 2: Через Postman MCP

Коллекция уже создана в вашем Postman workspace:

- **Workspace**: My Workspace
- **Collection ID**: `1edcb47b-9437-4848-977e-bf53a2994bd9`
- **Collection Name**: Event Processing System API

## 🚀 Подготовка к тестированию

### 1. Запуск приложения

```bash
# Запуск через Docker Compose
cd /Users/dog/WebstormProjects/test-task
docker-compose up -d

# Проверка статуса
docker-compose ps

# Логи приложения
docker-compose logs -f app
```

### 2. Выбор Environment

В Postman выберите environment **Event Processing - Local** в правом верхнем углу

## 🧪 Тестовые сценарии

### Сценарий 1: Event Processing (События)

#### 1.1 Создание события клиента ✅

**Request**: `Create Client Event`

```json
POST http://localhost:8080/api/events

{
  "entity": "client",
  "event": "created",
  "payload": {
    "id": "123",
    "name": "Test Client",
    "email": "test@example.com"
  }
}
```

**Expected Response** (200 OK):

```json
{
  "status": "success",
  "message": "Event processed successfully",
  "event_key": "client:created"
}
```

#### 1.2 Обновление события клиента ✅

**Request**: `Update Client Event`

```json
PUT http://localhost:8080/api/events

{
  "entity": "client",
  "event": "updated",
  "payload": {
    "id": "123",
    "name": "Updated Client",
    "email": "updated@example.com"
  }
}
```

#### 1.3 Удаление события клиента ✅

**Request**: `Delete Client Event`

```json
DELETE http://localhost:8080/api/events

{
  "entity": "client",
  "event": "deleted",
  "payload": {
    "id": "123"
  }
}
```

#### 1.4 Создание события заказа ✅

**Request**: `Create Order Event`

```json
POST http://localhost:8080/api/events

{
  "entity": "order",
  "event": "created",
  "payload": {
    "id": "456",
    "client_id": "824716",
    "status": "pending",
    "total_amount": 5000.00
  }
}
```

#### 1.5 Создание события визита ✅

**Request**: `Create Visit Event`

```json
POST http://localhost:8080/api/events

{
  "entity": "visit",
  "event": "created",
  "payload": {
    "id": "789",
    "client_id": "824716",
    "master_id": "101",
    "visit_date": "2025-10-01T14:00:00Z",
    "status": "scheduled"
  }
}
```

### Сценарий 2: Search API (Поиск)

#### 2.1 Поиск по адресу ✅

**Request**: `Search by Address (Мельникова)`

```
GET http://localhost:8080/api/search?q=Мельникова
```

**Expected Response**:

```json
{
  "query": "Мельникова",
  "results": [
    {
      "type": "salon",
      "id": 1,
      "name": "Барбершоп МужикиPRO",
      "address": "Мельникова, 38",
      "city": "Екатеринбург",
      "masters": [...]
    }
  ]
}
```

#### 2.2 Поиск по названию ✅

**Request**: `Search by Name (МужикиPRO)`

```
GET http://localhost:8080/api/search?q=МужикиPRO
```

#### 2.3 Поиск по городу ✅

**Request**: `Search by City (Екатеринбург)`

```
GET http://localhost:8080/api/search?q=Екатеринбург
```

#### 2.4 Поиск мастера по имени ✅

**Request**: `Search Master by Name (Дмитрий)`

```
GET http://localhost:8080/api/search?q=Дмитрий
```

**Expected Response**:

```json
{
  "query": "Дмитрий",
  "results": [
    {
      "type": "master",
      "id": 101,
      "full_name": "Дмитрий Голубев",
      "specialization": "ТОП-мастер",
      "salon": {
        "id": 1,
        "name": "Барбершоп МужикиPRO",
        "address": "Мельникова, 38",
        "city": "Екатеринбург"
      }
    }
  ]
}
```

#### 2.5 Поиск по специализации ✅

**Request**: `Search by Specialization (Барбер)`

```
GET http://localhost:8080/api/search?q=Барбер
```

### Сценарий 3: Client API

#### 3.1 Получить детали клиента с событиями ✅

**Request**: `Get Client Details (824716)`

```
GET http://localhost:8080/api/clients/824716
```

**Expected Response**:

```json
{
  "client": {
    "id": 824716,
    "city": "Екатеринбург",
    "owners": [...],
    "curator": {...},
    "manager": {...},
    "full_address": "Екатеринбург, ул. Мельникова, 38",
    "short_address": "Мельникова, 38",
    "chairs_count": 4
  },
  "events": [
    {
      "id": 1,
      "created_at": "2025-04-04T18:30:00Z",
      "created_by": {...},
      "title": "Изменено количество кресел",
      "comment": "Тут указываем часть комментария, если он есть",
      "changes": "3 → 4"
    }
  ]
}
```

#### 3.2 Получить сотрудников клиента ✅

**Request**: `Get Client Employees (824716)`

```
GET http://localhost:8080/api/clients/824716/employees
```

**Expected Response**:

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

#### 3.3 Получить другого клиента ✅

**Request**: `Get Client Details (824717)`

```
GET http://localhost:8080/api/clients/824717
```

## 🔍 Проверка ошибок

### Невалидное событие

```json
POST http://localhost:8080/api/events

{
  "entity": "invalid",
  "event": "created",
  "payload": {}
}
```

**Expected**: 400 Bad Request

### Несуществующий клиент

```
GET http://localhost:8080/api/clients/999999
```

**Expected**: 500 Internal Server Error (или 404 если реализована обработка)

### Пустой поисковый запрос

```
GET http://localhost:8080/api/search
```

**Expected**: 400 Bad Request

```json
query parameter 'q' is required
```

## 📊 Collection Runner (Автоматическое тестирование)

1. В Postman откройте коллекцию
2. Нажмите кнопку **Run** (▶️)
3. Выберите папку или всю коллекцию
4. Нажмите **Run Event Processing System API**
5. Просмотрите результаты

## ✅ Чеклист тестирования

- [ ] **Event Processing**

  - [ ] Create Client Event
  - [ ] Update Client Event
  - [ ] Delete Client Event
  - [ ] Create Order Event
  - [ ] Create Visit Event

- [ ] **Search API**

  - [ ] Search by Address
  - [ ] Search by Name
  - [ ] Search by City
  - [ ] Search Master by Name
  - [ ] Search by Specialization

- [ ] **Client API**

  - [ ] Get Client Details (824716)
  - [ ] Get Client Employees (824716)
  - [ ] Get Client Details (824717)

- [ ] **Error Handling**
  - [ ] Invalid entity type
  - [ ] Invalid event type
  - [ ] Missing query parameter
  - [ ] Non-existent client

## 🎯 Tips

1. **Используйте Tests** в Postman для автоматической проверки:

   ```javascript
   pm.test("Status code is 200", function () {
     pm.response.to.have.status(200);
   });

   pm.test("Response has status success", function () {
     var jsonData = pm.response.json();
     pm.expect(jsonData.status).to.eql("success");
   });
   ```

2. **Сохраняйте переменные** из ответов:

   ```javascript
   var jsonData = pm.response.json();
   pm.environment.set("client_id", jsonData.client.id);
   ```

3. **Используйте Pre-request Scripts** для подготовки данных:
   ```javascript
   pm.environment.set("timestamp", new Date().toISOString());
   ```

## 📝 Логи

Для просмотра логов приложения:

```bash
# Логи в реальном времени
docker-compose logs -f app

# Последние 100 строк
docker-compose logs --tail=100 app

# Логи PostgreSQL
docker-compose logs -f postgres
```

## 🐛 Troubleshooting

**Проблема**: Connection refused

**Решение**:

```bash
docker-compose ps  # Проверить статус
docker-compose up -d  # Перезапустить
```

**Проблема**: 500 Internal Server Error

**Решение**: Проверить логи и подключение к БД:

```bash
docker-compose logs app
docker-compose exec postgres psql -U eventuser -d eventdb -c "SELECT COUNT(*) FROM clients;"
```

Готово! Теперь у вас есть полная коллекция Postman для тестирования Event Processing System! 🎉
