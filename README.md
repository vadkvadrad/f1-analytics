# F1 Analytics Bot

Telegram бот для отслеживания Формулы-1 в реальном времени с автоматическим обновлением данных через API.

## Возможности

- 📅 Расписание гонок с автоматическим обновлением
- ⚡ Live-обновления во время сессий (через OpenF1)
- 🏆 Текущие стендинги (пилоты и команды)
- 🎯 Прогнозы на гонки
- 🔔 Уведомления о предстоящих событиях
- 📊 Детальная аналитика
- 🔄 Автоматическое обновление данных через API-Sports и OpenF1

## Установка

### Локальная разработка

1. Установите зависимости:
```bash
go mod download
```

2. Создайте файл `.env` на основе `.env.example`:
```bash
cp .env.example .env
```

Заполните необходимые переменные:
```env
DATABASE_URL=postgres://user:password@localhost:5432/f1_analytics?sslmode=disable
TG_TOKEN=your_telegram_bot_token
API_SPORTS_KEY=your_api_sports_key
ADMIN_IDS=123456789,987654321  # Telegram ID администраторов через запятую
PORT=8081
```

3. Получите API ключи:
   - **API-Sports**: https://api-sports.io/documentation/formula-1/v1
   - **OpenF1**: бесплатный, не требует ключа

4. Запустите миграции (если нужно):
```bash
go run migrations/auto.go
```

5. Запустите бота:
```bash
go run cmd/bot/main.go
```

### Docker Compose

1. Создайте файл `.env` на основе `.env.example`:
```bash
cp .env.example .env
```

2. Заполните переменные окружения в `.env` файле

3. Запустите через Docker Compose:
```bash
docker-compose up -d
```

4. Для просмотра логов:
```bash
docker-compose logs -f app
```

5. Для остановки:
```bash
docker-compose down
```

Примечание: При первом запуске Docker Compose автоматически соберет образ из Dockerfile.

## Админ-команды

После добавления вашего Telegram ID в `ADMIN_IDS`, доступны команды:

- `/admin_update_full` - полное обновление всех данных
- `/admin_update_schedule` - обновление расписания гонок
- `/admin_update_drivers` - обновление пилотов и команд
- `/admin_update_standings` - обновление стендингов
- `/admin_force_race <race_id>` - принудительное обновление конкретной гонки
- `/admin_update_race_results <race_id> <session_type>` - обновление результатов

## Автоматическое обновление

Cron-джобы автоматически обновляют данные:
- **Расписание**: каждые 6 часов
- **Пилоты и команды**: раз в сутки (в 2:00)
- **Стендинги**: каждые 12 часов
- **Результаты гонок**: каждые 30 минут (проверка завершенных)

## Структура проекта

```
internal/
├── api/              # API клиенты
│   ├── apisports/    # API-Sports клиент
│   └── openf1/       # OpenF1 клиент
├── bot/              # Telegram бот
│   ├── admin/        # Админ-команды
│   ├── handlers/     # Обработчики
│   ├── keyboards/    # Клавиатуры
│   ├── live/         # Live-обновления
│   └── messages/     # Форматирование сообщений
├── config/           # Конфигурация
├── cron/             # Cron-планировщик
├── models/           # Модели данных
├── repisitories/     # Репозитории (доступ к данным)
└── services/         # Бизнес-логика
    └── updater/      # Обновление данных из API
```

## Использование

После запуска бота отправьте `/start` в Telegram для начала работы.

## API Источники

- **API-Sports**: основной источник для расписания, результатов, стендингов
- **OpenF1**: детальная телеметрия и live-данные во время сессий
