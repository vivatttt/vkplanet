# Интеграция VK Planet с MAX Messenger

## 📱 Как работает авторизация

Когда пользователь открывает Mini App из MAX мессенджера (через бота), MAX передает параметры через URL:

```
https://your-app.com?user_id=8800aa56-9e88-40f1-aac6-4d23598d5c5b&action=scan
```

## 🔐 Автоматическая авторизация

Приложение автоматически:
1. Читает `user_id` из URL параметров
2. Сохраняет его в `localStorage`
3. Использует для всех API запросов
4. При наличии параметра `action` — перенаправляет на нужную страницу

### Параметры URL

| Параметр | Описание | Пример |
|----------|----------|--------|
| `user_id` | ID пользователя VK Planet | `8800aa56-9e88-40f1-aac6-4d23598d5c5b` |
| `action` | Действие при открытии | `scan`, `charity`, `profile` |

### Примеры URL

```bash
# Открыть на главной странице
https://your-app.com?user_id=USER_ID

# Открыть страницу сканирования QR
https://your-app.com?user_id=USER_ID&action=scan

# Открыть страницу благотворительности
https://your-app.com?user_id=USER_ID&action=charity

# Открыть профиль пользователя
https://your-app.com?user_id=USER_ID&action=profile
```

## 🤖 Настройка бота MAX

### Кнопка для открытия Mini App

```go
// Главное меню бота
keyboard := b.api.Messages.NewKeyboardBuilder()

// Кнопка для открытия Mini App
miniAppURL := fmt.Sprintf("%s?user_id=%s", b.miniAppURL, userID)
keyboard.AddRow().
    AddLink("🌍 Открыть VK Planet", schemes.POSITIVE, miniAppURL)

// Кнопка для открытия сканера QR
scanURL := fmt.Sprintf("%s?user_id=%s&action=scan", b.miniAppURL, userID)
keyboard.AddRow().
    AddLink("📱 Сканировать QR", schemes.POSITIVE, scanURL)

// Кнопка для открытия благотворительности
charityURL := fmt.Sprintf("%s?user_id=%s&action=charity", b.miniAppURL, userID)
keyboard.AddRow().
    AddLink("❤️ Благотворительность", schemes.NEGATIVE, charityURL)
```

## 🧪 Тестирование локально

### Без MAX (для разработки)

1. Откройте DevTools (F12) → Console
2. Выполните:
```javascript
localStorage.setItem('userId', '8800aa56-9e88-40f1-aac6-4d23598d5c5b');
location.reload();
```

### С параметрами URL (симуляция MAX)

```
http://localhost:5178?user_id=8800aa56-9e88-40f1-aac6-4d23598d5c5b
http://localhost:5178?user_id=8800aa56-9e88-40f1-aac6-4d23598d5c5b&action=scan
http://localhost:5178?user_id=8800aa56-9e88-40f1-aac6-4d23598d5c5b&action=charity
```

## 🔧 API утилиты

### `src/utils/max.ts`

```typescript
// Получить user_id из URL
getUserIdFromUrl(): string | null

// Получить action из URL
getActionFromUrl(): string | null

// Получить user_id из localStorage
getUserIdFromStorage(): string | null

// Сохранить user_id в localStorage
setUserIdToStorage(userId: string): void

// Получить текущий user_id (из URL или localStorage)
getCurrentUserId(): string | null

// Очистить user_id
clearUserId(): void
```

## 🚀 Деплой в production

### Переменные окружения

В `.env.production`:

```env
VITE_API_URL=https://api.your-domain.com/api/v1
```

### CORS настройки на бэкенде

Убедитесь, что в `backend/services/planet/cmd/server/main.go` разрешены запросы с домена MAX:

```go
func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "https://max.ru")
        // ... или "*" для разработки
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}
```

## 📝 Логи и отладка

При загрузке приложения в консоли браузера вы увидите:

```
✅ User ID загружен: 8800aa56-9e88-40f1-aac6-4d23598d5c5b
📱 Действие из MAX: scan
```

Или, если user_id не найден:

```
⚠️ User ID не найден. Для тестирования выполните в консоли:
localStorage.setItem("userId", "YOUR_USER_ID"); location.reload();
```

## 🔐 Безопасность

### Важно!

1. **Не используйте user_id из URL напрямую для критических операций** — в production следует:
   - Верифицировать токен от MAX
   - Использовать signed tokens
   - Проверять подпись запроса

2. **Текущая реализация подходит для MVP**, но в production рекомендуется:
   - Добавить JWT токены
   - Реализовать OAuth через MAX
   - Проверять подпись параметров URL

### Пример защищенной авторизации (для production)

```typescript
// src/utils/maxAuth.ts
export async function verifyMaxAuth(userId: string, signature: string): Promise<boolean> {
  // Проверить подпись от MAX
  const response = await fetch(`${API_URL}/auth/verify`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: userId, signature })
  });
  
  return response.ok;
}
```

## 📚 Дополнительные ресурсы

- [MAX Developer Platform](https://dev.max.ru)
- [MAX Bot API Documentation](https://dev.max.ru/docs/chatbots/bots-coding/library/go)
- [MAX Mini Apps Documentation](https://dev.max.ru/docs/mini-apps)

## 🆘 Troubleshooting

### Проблема: User ID не сохраняется

**Решение:** Убедитесь, что localStorage не заблокирован настройками браузера.

### Проблема: CORS ошибки

**Решение:** Проверьте настройки CORS на бэкенде и добавьте домен MAX в allowed origins.

### Проблема: Action не срабатывает

**Решение:** Проверьте, что параметр `action` передается в URL и соответствует одному из: `scan`, `charity`, `profile`.

---

**Последнее обновление:** Ноябрь 2025

