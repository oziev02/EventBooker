# EventBooker

Сервис бронирования мероприятий с автоматической отменой неоплаченных бронирований.

## Описание

EventBooker - это веб-приложение для управления бронированием мест на мероприятиях. Система позволяет администраторам создавать мероприятия с ограниченным количеством мест, а пользователям - бронировать места с автоматическим истечением срока бронирования при отсутствии оплаты.

## Основные возможности

- Создание мероприятий с настраиваемым количеством мест
- Бронирование мест пользователями
- Подтверждение (оплата) бронирований
- Автоматическая отмена неоплаченных бронирований по истечении срока
- Веб-интерфейс для пользователей и администраторов
- REST API для интеграции с внешними системами
- Система аутентификации и авторизации с ролями (администратор/пользователь)
- Настраиваемый срок жизни брони для каждого мероприятия
- Защита от гонок данных при бронировании через транзакции
- Фоновый обработчик для автоматической очистки просроченных бронирований

## Технологический стек

- **Язык**: Go 1.24+
- **Веб-фреймворк**: Gin
- **ORM**: GORM
- **База данных**: PostgreSQL (production), SQLite (development)
- **Аутентификация**: Cookie-based sessions
- **Логирование**: Zap (структурированное логирование)
- **Контейнеризация**: Docker и Docker Compose

## Требования

- Go 1.21 или выше (для локальной разработки)
- Docker и Docker Compose (рекомендуется для production)
- PostgreSQL 16+ (используется в production, SQLite доступен для разработки)

## Быстрый старт с Docker (Рекомендуется)

1. Клонируйте репозиторий:
```bash
git clone https://github.com/oziev02/EventBooker.git
cd EventBooker
```

2. Создайте файл `.env` на основе `.env.example`:
```bash
cp .env.example .env
# Отредактируйте .env при необходимости
```

3. Запустите приложение с Docker Compose:
```bash
docker-compose up -d
```

Приложение будет доступно на `http://localhost:8080`

Для просмотра логов:
```bash
docker-compose logs -f app
```

Для остановки:
```bash
docker-compose down
```

## Локальная установка (без Docker)

1. Клонируйте репозиторий:
```bash
git clone https://github.com/oziev02/EventBooker.git
cd EventBooker
```

2. Установите зависимости:
```bash
go mod download
```

3. Создайте файл `.env` на основе `.env.example`:
```bash
cp .env.example .env
```

4. Настройте переменные окружения в `.env`:
```env
SERVER_PORT=8080
DB_DRIVER=postgres  # или sqlite для разработки
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=eventbooker
DB_SSLMODE=disable
SESSION_SECRET=your-strong-secret-key
BOOKING_EXPIRATION_MINUTES=30
BOOKING_CLEANUP_INTERVAL_MINUTES=5
LOG_LEVEL=info
```

5. Запустите сервер:
```bash
go run cmd/server/main.go
```

Или скомпилируйте и запустите:
```bash
go build -o eventbooker cmd/server/main.go
./eventbooker
```

## Использование

### Веб-интерфейс

После запуска сервера откройте браузер и перейдите на `http://localhost:8080`

**Учетные данные администратора по умолчанию:**
- Email: `admin@eventbooker.com`
- Пароль: `admin123`

**Примечание**: Измените пароль администратора после первого входа в production окружении.

### API Endpoints

#### Создание мероприятия
```http
POST /api/v1/events
Content-Type: application/json
Authorization: Required (Admin)

{
  "title": "Концерт",
  "description": "Описание концерта",
  "date": "2024-12-31T20:00:00Z",
  "total_seats": 100,
  "requires_payment": true,
  "booking_expiration": 30
}
```

#### Получение списка мероприятий
```http
GET /api/v1/events
```

#### Получение информации о мероприятии
```http
GET /api/v1/events/{id}
```

#### Бронирование места
```http
POST /api/v1/events/{id}/book
Content-Type: application/json
Authorization: Required

{
  "seats": 2
}
```

#### Подтверждение брони
```http
POST /api/v1/events/{id}/confirm?booking_id={booking_id}
Authorization: Required
```

#### Health Check
```http
GET /health
```

Возвращает статус сервиса:
```json
{
  "status": "ok",
  "service": "eventbooker"
}
```

## Структура проекта

```
EventBooker/
├── cmd/
│   └── server/
│       └── main.go              # Точка входа приложения
├── internal/
│   ├── config/                  # Конфигурация приложения
│   ├── models/                  # Модели данных (User, Event, Booking)
│   ├── repository/              # Слой доступа к данным
│   ├── service/                 # Бизнес-логика
│   ├── handler/                 # HTTP handlers (API и веб)
│   ├── middleware/              # HTTP middleware
│   └── worker/                  # Фоновые задачи
├── pkg/
│   └── logger/                  # Утилита логирования
├── web/
│   ├── templates/               # HTML шаблоны
│   └── static/                  # Статические файлы (CSS, JS)
├── storage/
│   └── db/                      # SQLite база данных (для разработки)
├── docker-compose.yml           # Docker Compose конфигурация
├── Dockerfile                   # Docker образ приложения
├── go.mod                       # Go модули
└── README.md                    # Документация
```

Подробное описание архитектуры см. в файле [ARCHITECTURE.md](ARCHITECTURE.md).

## Особенности реализации

### Безопасность

- **Хеширование паролей**: Используется bcrypt с дефолтным cost factor
- **Сессии**: Управление сессиями через secure cookies с настраиваемым секретом
- **Авторизация**: Middleware для проверки аутентификации и ролей пользователей

### Надежность

- **Транзакции**: Все операции с бронированием используют транзакции с блокировками (FOR UPDATE) для предотвращения гонок данных
- **Graceful Shutdown**: Корректное завершение работы сервера с таймаутом 10 секунд
- **Обработка ошибок**: Middleware для перехвата паник и логирования ошибок
- **Health Check**: Endpoint для мониторинга состояния сервиса

### Производительность

- **Connection Pooling**: Настройка пула соединений с БД (максимум 100 соединений, 10 idle)
- **Индексы**: Индексы на ключевых полях для оптимизации запросов
- **Ленивая загрузка**: Использование Preload для оптимизации запросов с отношениями

### Логирование

- **Структурированное логирование**: Использование zap для структурированных логов
- **Уровни логирования**: Настраиваемый уровень логирования (debug, info, warn, error)
- **Middleware логирования**: Автоматическое логирование всех HTTP запросов

### Фоновые задачи

- **Booking Cleaner**: Автоматическая отмена просроченных бронирований через заданный интервал
- **Настраиваемый интервал**: Интервал очистки настраивается через переменные окружения

## Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|------------|----------|----------------------|
| `SERVER_PORT` | Порт HTTP сервера | `8080` |
| `DB_DRIVER` | Драйвер БД (postgres/sqlite) | `postgres` |
| `DB_HOST` | Хост БД | `localhost` |
| `DB_PORT` | Порт БД | `5432` |
| `DB_USER` | Пользователь БД | `postgres` |
| `DB_PASSWORD` | Пароль БД | - |
| `DB_NAME` | Имя БД | `eventbooker` |
| `DB_SSLMODE` | Режим SSL для PostgreSQL | `disable` |
| `SESSION_SECRET` | Секретный ключ для сессий | `change-me-in-production-use-strong-random-string` |
| `BOOKING_EXPIRATION_MINUTES` | Время жизни брони по умолчанию (минуты) | `30` |
| `BOOKING_CLEANUP_INTERVAL_MINUTES` | Интервал очистки просроченных бронирований (минуты) | `5` |
| `LOG_LEVEL` | Уровень логирования (debug/info/warn/error) | `info` |

## Разработка

### Запуск в режиме разработки

Для разработки можно использовать SQLite:

```env
DB_DRIVER=sqlite
```

База данных будет создана автоматически в `storage/db/eventbooker.db`.

### Тестирование

```bash
go test ./...
```

### Форматирование кода

```bash
go fmt ./...
```

### Проверка кода

```bash
go vet ./...
```

## Production рекомендации

1. **Измените SESSION_SECRET**: Используйте сильный случайный ключ для сессий
2. **Измените пароль администратора**: Смените пароль по умолчанию после первого входа
3. **Настройте SSL**: Используйте `DB_SSLMODE=require` для PostgreSQL в production
4. **Настройте логирование**: Установите `LOG_LEVEL=info` или `LOG_LEVEL=warn` для production
5. **Используйте reverse proxy**: Рекомендуется использовать Nginx или другой reverse proxy перед приложением
6. **Мониторинг**: Настройте мониторинг через `/health` endpoint
7. **Резервное копирование**: Настройте регулярное резервное копирование базы данных

## Лицензия

MIT
