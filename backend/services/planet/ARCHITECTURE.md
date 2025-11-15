# Planet Service - Architecture

## Общая архитектура

Planet Service построен по принципам **Clean Architecture** с четким разделением на слои:

```
┌─────────────────────────────────────────────────┐
│           Presentation Layer (Handlers)         │
│  HTTP endpoints, request validation, response   │
└─────────────────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────┐
│           Business Logic Layer (Services)       │
│  Core business rules, calculations, validation  │
└─────────────────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────┐
│         Data Access Layer (Repositories)        │
│   Database queries, transactions, CRUD ops      │
└─────────────────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────┐
│               Database (PostgreSQL)             │
└─────────────────────────────────────────────────┘
```

## Структура проекта

```
planet/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа, инициализация
├── internal/
│   ├── client/                  # Внешние API клиенты
│   │   └── vk_stub.go          # Клиент для VK Stub
│   ├── config/                  # Конфигурация
│   │   └── config.go
│   ├── database/                # База данных
│   │   └── database.go         # Подключение, миграции
│   ├── domain/                  # Доменные модели
│   │   ├── models.go           # Модели БД
│   │   └── dto.go              # DTO для API
│   ├── handler/                 # HTTP обработчики
│   │   ├── user.go
│   │   ├── qr.go
│   │   ├── stats.go
│   │   ├── leaderboard.go
│   │   ├── charity.go
│   │   └── purchase.go
│   ├── repository/              # Слой доступа к данным
│   │   ├── user.go
│   │   ├── transaction.go
│   │   ├── qr_scan.go
│   │   ├── donation.go
│   │   └── purchase.go
│   └── service/                 # Бизнес-логика
│       ├── user.go
│       ├── qr.go
│       ├── stats.go
│       ├── leaderboard.go
│       ├── charity.go
│       └── purchase.go
├── go.mod
├── go.sum
└── Dockerfile
```

## Слои приложения

### 1. Presentation Layer (Handlers)

**Ответственность:**
- Обработка HTTP запросов
- Валидация входных данных
- Маршалинг/демаршалинг JSON
- Формирование HTTP ответов
- Обработка ошибок на уровне HTTP

**Файлы:** `internal/handler/*.go`

**Принципы:**
- Минимальная логика
- Делегирование бизнес-логики сервисам
- Стандартизированные ответы на ошибки
- Использование Gin для роутинга

**Пример:**
```go
func (h *UserHandler) GetProfile(c *gin.Context) {
    userID := c.Param("user_id")
    
    profile, err := h.userService.GetUserProfile(userID)
    if err != nil {
        // Обработка ошибок
        return
    }
    
    c.JSON(http.StatusOK, profile)
}
```

### 2. Business Logic Layer (Services)

**Ответственность:**
- Реализация бизнес-правил
- Координация между репозиториями
- Транзакционность операций
- Валидация на уровне бизнес-логики
- Вычисления (например, расчет баллов)

**Файлы:** `internal/service/*.go`

**Основные сервисы:**

#### UserService
- Создание пользователей
- Генерация уникальных идентификаторов
- Получение профиля

#### QRService
- Декодирование QR-кодов
- Проверка дубликатов сканирований
- Расчет баллов за пластик/алюминий
- Начисление баллов (личные + VK бонус)
- Обновление статистики пользователя

#### StatsService
- Агрегация глобальной статистики
- Подсчет пользователей, материалов, донатов

#### LeaderboardService
- Формирование рейтинга пользователей
- Пагинация результатов

#### CharityService
- Интеграция с VK Stub для получения фондов
- Обработка донатов
- Пополнение благотворительного баланса

#### PurchaseService
- Обработка покупок подписок
- Списание баллов
- Интеграция с VK Stub

**Принципы:**
- Транзакционность критичных операций
- Декомпозиция сложной логики
- Явное управление ошибками
- Избегание дублирования кода

### 3. Data Access Layer (Repositories)

**Ответственность:**
- CRUD операции с БД
- Сложные запросы
- Агрегации
- Управление транзакциями БД

**Файлы:** `internal/repository/*.go`

**Основные репозитории:**

#### UserRepository
- CRUD пользователей
- Обновление балансов (атомарно)
- Обновление статистики вторсырья
- Получение лидерборда
- Глобальная статистика

#### TransactionRepository
- Создание транзакций
- История по пользователю
- Подсчет выданных баллов

#### QRScanRepository
- Сохранение сессий сканирования
- Проверка обработанных сессий
- Защита от повторов

#### DonationRepository
- Сохранение донатов
- Статистика донатов

#### PurchaseRepository
- Сохранение покупок
- История покупок

**Принципы:**
- Использование GORM для ORM
- Атомарные обновления балансов
- Индексы для производительности
- Безопасность от SQL injection

### 4. Domain Layer

**Ответственность:**
- Определение структур данных
- Модели БД
- DTO для API
- Перечисления (enums)

**Файлы:** 
- `internal/domain/models.go` - модели БД
- `internal/domain/dto.go` - DTO для API

**Модели:**

#### User
```go
type User struct {
    ID              string
    Identifier      string  // LLLL-DDDDDD
    PersonalPoints  int64
    CharityPoints   int64
    PlasticCount    int64
    AluminiumCount  int64
    CreatedAt       time.Time
    UpdatedAt       time.Time
}
```

#### Transaction
```go
type Transaction struct {
    ID          string
    UserID      string
    Type        TransactionType  // qr_scan, donation, purchase, top_up, vk_bonus
    BalanceType BalanceType      // personal, charity
    Amount      int64
    Description string
    Metadata    string           // JSON для дополнительной информации
    CreatedAt   time.Time
}
```

#### QRScanSession
```go
type QRScanSession struct {
    ID             string
    UserID         string
    SessionGuid    string   // Уникальный идентификатор сессии
    MachineID      int64
    PlasticCount   int64
    AluminiumCount int64
    PointsAwarded  int64
    Processed      bool
    CreatedAt      time.Time
}
```

### 5. External Clients

**Ответственность:**
- Интеграция с внешними API
- HTTP клиенты
- Обработка ошибок сети

**Файлы:** `internal/client/*.go`

#### VKStubClient
- Получение списка благотворительных фондов
- Получение информации о конкретном фонде
- Отправка донатов
- Покупка подписок

## Потоки данных

### 1. Сканирование QR-кода

```
Client
  │
  └─> POST /api/v1/users/:user_id/qr/scan
        │
        └─> QRHandler.ScanQR()
              │
              ├─> UserService.GetOrCreateUser()
              │     └─> UserRepository.GetByID() / Create()
              │
              └─> QRService.ScanQR()
                    │
                    ├─> decodeQRCode()              # Декодирование base64 + JSON
                    ├─> QRScanRepository.IsSessionProcessed()  # Проверка дубликатов
                    ├─> calculatePoints()           # Расчет баллов
                    │
                    └─> DB Transaction:
                          ├─> QRScanRepository.Create()
                          ├─> UserRepository.UpdateBalance() x2
                          ├─> UserRepository.UpdateRecyclingStats()
                          └─> TransactionRepository.Create() x2
```

### 2. Донат на благотворительность

```
Client
  │
  └─> POST /api/v1/users/:user_id/donate
        │
        └─> CharityHandler.Donate()
              │
              ├─> UserService.GetOrCreateUser()
              │
              └─> CharityService.Donate()
                    │
                    └─> DB Transaction:
                          ├─> UserRepository.DeductBalance()    # Списание баллов
                          ├─> VKStubClient.Donate()            # Внешний API
                          ├─> TransactionRepository.Create()
                          └─> DonationRepository.Create()
```

### 3. Получение лидерборда

```
Client
  │
  └─> GET /api/v1/leaderboard?limit=50&offset=0
        │
        └─> LeaderboardHandler.GetLeaderboard()
              │
              └─> LeaderboardService.GetLeaderboard()
                    │
                    └─> UserRepository.GetLeaderboard()
                          └─> ORDER BY (plastic_count + aluminium_count) DESC
```

## Транзакционность

Критичные операции выполняются в транзакциях БД:

1. **Сканирование QR-кода** - атомарное начисление баллов и обновление статистики
2. **Донат** - атомарное списание баллов и создание записи
3. **Покупка** - атомарное списание баллов и создание записи
4. **Пополнение** - атомарное начисление баллов

Использование `gorm.DB.Transaction()`:

```go
err := s.db.Transaction(func(tx *gorm.DB) error {
    // Операции в транзакции
    // При ошибке - автоматический rollback
    // При успехе - commit
    return nil
})
```

## Безопасность

### 1. SQL Injection
- Использование GORM с prepared statements
- Параметризованные запросы

### 2. Конкурентность
- Атомарные обновления балансов через `gorm.Expr()`
- Транзакции БД для критичных операций
- Уникальные индексы для защиты от дубликатов

### 3. Валидация
- Валидация на уровне handlers (binding)
- Валидация на уровне services (бизнес-правила)
- Проверка положительных значений для сумм

## Масштабируемость

### Горизонтальное масштабирование
- Stateless сервис
- Можно запускать несколько инстансов
- Load balancer перед сервисами

### База данных
- Индексы на часто запрашиваемые поля
- Connection pooling
- Prepared statements для производительности

### Кэширование (будущее)
- Redis для кэширования лидерборда
- Redis для кэширования статистики
- Redis для кэширования списка фондов

## Мониторинг и логирование

### Логи
- Структурированное логирование
- Уровни: INFO, ERROR, DEBUG
- Логирование всех ошибок
- Логирование важных операций

### Метрики (будущее)
- Количество запросов
- Время обработки
- Количество ошибок
- Размер БД
- Активные соединения

### Healthchecks
- `GET /api/v1/health` - проверка работоспособности
- Проверка подключения к БД
- Проверка подключения к VK Stub

## Тестирование

### Unit тесты
- Тестирование services
- Тестирование handlers
- Мокирование зависимостей

### Integration тесты
- Тестирование с реальной БД
- Тестирование API endpoints
- Тестирование транзакций

### E2E тесты
- Тестирование полных сценариев
- Тестирование интеграций

## Будущие улучшения

1. **Аутентификация и авторизация**
   - JWT токены
   - OAuth2 с VK
   - Роли пользователей

2. **Кэширование**
   - Redis для частых запросов
   - Кэш лидерборда
   - Кэш статистики

3. **Очереди**
   - RabbitMQ/Kafka для асинхронных задач
   - Обработка донатов в фоне
   - Отправка уведомлений

4. **Метрики**
   - Prometheus для метрик
   - Grafana для визуализации

5. **Event Sourcing**
   - История всех изменений
   - Восстановление состояния

6. **CQRS**
   - Разделение чтения и записи
   - Оптимизация запросов


