# VK Planet

**VK Planet** - социальное мини-приложение в мессенджере MAX для приобщения молодых людей к экологической культуре и благотворительности.

Проект реализует мини-приложение внутри мессенджера MAX с авторизацией через бота и не будет полностью функционировать просто при открытии в браузере.

### Протестировать функционал

**Приложение** уже развернуто на сервере и отвечает на запросы, достаточно написать по ссылке https://max.ru/t390_hakaton_bot

Для тестирования очень рекомендуется обращаться именно к развернутому инстансу, а не локальной развертке, так как локально база пустая и некоторый функционал просто не будет виден.

### Развернуть локально

Проект разворачивается в 6 Docker контейнерах с помощью Docker Compose.

#### Требования

- Docker
- Docker Compose

#### Быстрый старт

1. Создайте `.env` файл в корне проекта (опционально, только если нужно запустить бота):
```bash
MAX_BOT_TOKEN=your_bot_token_here
MAX_MINI_APP_URL=your_mini_app_url_here
```

2. Запустите все контейнеры:
```bash
docker-compose up -d --build
```

3. Проверьте статус контейнеров:
```bash
docker-compose ps
```

#### Доступ к сервисам

- **Frontend**: http://localhost/vkplanet/
- **API**: http://localhost/api/v1
- **Health check**: http://localhost/api/v1/health
- **VK Stub API**: http://localhost:8001
- **EcoServices Stub API**: http://localhost:8002
- **PostgreSQL**: localhost:5432
  - User: `postgres`
  - Password: `postgres`
  - Databases: `planet_db`, `vk_stub`, `ecoservices_stub`

#### Структура контейнеров

1. **postgres** - база данных PostgreSQL (3 базы данных)
2. **planet_app** - основной Go бэкенд (порт 8080)
3. **vk_stub** - заглушка VK API на Python (порт 8001)
4. **ecoservices_stub** - заглушка EcoServices API на Python (порт 8002)
5. **planet_bot** - Go бот для MAX мессенджера (требует MAX_BOT_TOKEN)
6. **frontend** - React фронтенд на nginx (порт 80)

#### Миграции

Миграции выполняются автоматически при запуске контейнеров:
- **planet_app**: GORM миграции выполняются при старте сервера
- **vk_stub**: Alembic миграции выполняются через entrypoint.sh
- **ecoservices_stub**: Инициализация БД выполняется через entrypoint.sh

#### Управление контейнерами

Остановить все контейнеры:
```bash
docker-compose down
```

Остановить и удалить volumes (удалит все данные БД):
```bash
docker-compose down -v
```

Пересобрать после изменений в коде:
```bash
docker-compose up -d --build
```

Пересобрать конкретный сервис:
```bash
docker-compose build planet_app
docker-compose up -d planet_app
```

Просмотр логов:
```bash
docker-compose logs -f
docker-compose logs planet_app
docker-compose logs vk_stub
```

Перезапуск сервиса:
```bash
docker-compose restart planet_app
```

#### Подключение к базе данных

```bash
docker-compose exec postgres psql -U postgres -d planet_db
```