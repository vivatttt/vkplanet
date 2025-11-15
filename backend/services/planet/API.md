# Planet API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Endpoints

### Health Check

#### GET /health
Проверка работоспособности сервиса.

**Response:**
```json
{
  "status": "ok"
}
```

---

## Users

### POST /users
Создать нового пользователя.

**Response:**
```json
{
  "id": "uuid",
  "identifier": "ABCD-123456",
  "personal_points": 0,
  "charity_points": 0,
  "plastic_count": 0,
  "aluminium_count": 0,
  "created_at": "2025-11-12T10:00:00Z",
  "updated_at": "2025-11-12T10:00:00Z"
}
```

### GET /users/:user_id
Получить профиль пользователя.

**Response:**
```json
{
  "id": "uuid",
  "identifier": "ABCD-123456",
  "personal_points": 100,
  "charity_points": 200,
  "plastic_count": 5,
  "aluminium_count": 3,
  "created_at": "2025-11-12T10:00:00Z"
}
```

---

## QR Code Scanning

### POST /users/:user_id/qr/scan
Сканировать QR-код и начислить баллы.

**Request:**
```json
{
  "qr_code_base64": "eyJzY2hlbWFWZXJzaW9uIjoxLCJzZXNzaW9uR3VpZCI6IjM3Y2JkZWJjLTUxM2ItNDFlMy04M2JiLWRhYzZmODQ1NTYyMyIsIm1hY2hpbmVJZCI6MTc5MCwicGxhc3RpY0NvdW50IjoxLCJhbHVtaW5pdW1Db3VudCI6MH0="
}
```

**Response:**
```json
{
  "success": true,
  "personal_points_awarded": 10,
  "charity_points_awarded": 20,
  "message": "VK удваивает ваши баллы и добавляет 20 баллов для благотворительности"
}
```

**Error Responses:**
- `409 Conflict` - Уже начислили (QR-код уже был отсканирован)
- `400 Bad Request` - Неверный формат QR-кода

---

## Statistics

### GET /stats
Получить глобальную статистику.

**Response:**
```json
{
  "total_users": 1000,
  "total_plastic_count": 5000,
  "total_aluminium_count": 3000,
  "total_points_issued": 100000,
  "total_donations": 500,
  "total_donations_amount": 50000
}
```

---

## Leaderboard

### GET /leaderboard?limit=50&offset=0
Получить лидерборд пользователей.

**Query Parameters:**
- `limit` (optional, default: 50, max: 100) - количество записей
- `offset` (optional, default: 0) - смещение

**Response:**
```json
{
  "entries": [
    {
      "rank": 1,
      "user_identifier": "ABCD-123456",
      "total_items": 100,
      "plastic_count": 60,
      "aluminium_count": 40
    }
  ],
  "limit": 50,
  "offset": 0
}
```

---

## Charity Funds

### GET /funds?category=children&status=active&limit=50&offset=0
Получить список благотворительных фондов.

**Query Parameters:**
- `category` (optional) - категория фонда
- `status` (optional) - статус фонда
- `limit` (optional, default: 50)
- `offset` (optional, default: 0)

**Response:**
```json
{
  "items": [
    {
      "id": "fund-id",
      "title": "Fund Title",
      "description": "Fund Description",
      "city": "Moscow",
      "collected_amount": 100000,
      "target_amount": 500000,
      "category": "children",
      "status": "active",
      "detail_url": "https://dobro.mail.ru/...",
      "image_url": "https://...",
      "last_updated": "2025-11-12T10:00:00Z",
      "created_at": "2025-11-12T10:00:00Z"
    }
  ],
  "total": 100,
  "limit": 50,
  "offset": 0
}
```

### GET /funds/:fund_id
Получить информацию о конкретном фонде.

**Response:**
```json
{
  "id": "fund-id",
  "title": "Fund Title",
  "description": "Fund Description",
  "city": "Moscow",
  "collected_amount": 100000,
  "target_amount": 500000,
  "category": "children",
  "status": "active",
  "detail_url": "https://dobro.mail.ru/...",
  "image_url": "https://...",
  "last_updated": "2025-11-12T10:00:00Z",
  "created_at": "2025-11-12T10:00:00Z"
}
```

---

## Donations

### POST /users/:user_id/donate
Сделать донат на благотворительный фонд.

**Request:**
```json
{
  "fund_id": "fund-id",
  "amount": 100
}
```

**Response:**
```json
{
  "success": true,
  "transaction_id": "uuid",
  "message": "Donation successful"
}
```

**Error Responses:**
- `400 Bad Request` - Недостаточно средств на благотворительном балансе

---

## Charity Balance

### POST /users/:user_id/topup
Пополнить благотворительный баланс.

**Request:**
```json
{
  "amount": 100
}
```

**Response:**
```json
{
  "success": true,
  "transaction_id": "uuid",
  "new_balance": 200,
  "message": "Top up successful"
}
```

---

## Purchases

### POST /users/:user_id/purchase
Купить подписку или виртуальный товар.

**Request:**
```json
{
  "service_type": "vk_music",
  "duration_months": 1,
  "amount": 100
}
```

**Response:**
```json
{
  "success": true,
  "transaction_id": "uuid",
  "message": "Purchase successful"
}
```

**Error Responses:**
- `400 Bad Request` - Недостаточно средств на личном балансе

---

## QR Code Format

QR-код должен быть закодирован в base64 и содержать JSON следующего формата:

```json
{
  "schemaVersion": 1,
  "sessionGuid": "37cbdebc-513b-41e3-83bb-dac6f8455623",
  "machineId": 1790,
  "plasticCount": 1,
  "aluminiumCount": 0
}
```

### Пример генерации QR-кода (JavaScript):

```javascript
const qrData = {
  schemaVersion: 1,
  sessionGuid: "37cbdebc-513b-41e3-83bb-dac6f8455623",
  machineId: 1790,
  plasticCount: 1,
  aluminiumCount: 0
};

const qrCodeBase64 = btoa(JSON.stringify(qrData));
console.log(qrCodeBase64);
```

### Пример генерации QR-кода (Python):

```python
import json
import base64

qr_data = {
    "schemaVersion": 1,
    "sessionGuid": "37cbdebc-513b-41e3-83bb-dac6f8455623",
    "machineId": 1790,
    "plasticCount": 1,
    "aluminiumCount": 0
}

qr_code_base64 = base64.b64encode(json.dumps(qr_data).encode()).decode()
print(qr_code_base64)
```

---

## Error Responses

Все эндпоинты могут возвращать следующие ошибки:

### 400 Bad Request
```json
{
  "error": "invalid request",
  "message": "detailed error message"
}
```

### 404 Not Found
```json
{
  "error": "not found",
  "message": "resource not found"
}
```

### 409 Conflict
```json
{
  "error": "already processed",
  "message": "уже начислили"
}
```

### 500 Internal Server Error
```json
{
  "error": "internal server error",
  "message": "detailed error message"
}
```


