# Product Monitor

Небольшой сервис на Go для мониторинга товаров в интернет-магазине. Приложение периодически или однократно загружает страницу каталога, парсит товары, сохраняет новые позиции в MySQL и отправляет уведомления о найденных новинках в VK.

## Возможности

- Загрузка HTML-страницы каталога по HTTP.
- Парсинг карточек товаров через `goquery`.
- Определение новых товаров по `product_id`.
- Сохранение новых товаров в таблицу MySQL `products`.
- Отправка уведомлений о новых товарах через VK API (`messages.send`).
- Два режима работы: однократная проверка или периодический запуск по интервалу.

## Стек

- Go (`go.mod`: `go 1.26.3`, module `github.com/Tao309/go-product-monitor`)
- MySQL + `sqlx` + `go-sql-driver/mysql`
- `goquery` для парсинга HTML
- `godotenv` для загрузки переменных окружения из `.env`
- VK API для уведомлений

## Структура проекта

```text
.
├── bootstrap/      # Инициализация окружения, БД и notifier
├── db/             # Подключение к MySQL
├── fetcher/        # HTTP-загрузка страницы каталога
├── internal/
│   └── messenger/
│       └── vk/     # Клиент VK API
├── models/         # Модели ParsedProduct и Product
├── notifier/       # Формирование и отправка уведомлений
├── parser/         # Парсинг товаров из HTML
├── repositories/   # Работа с таблицей products
├── scheduler/      # Режимы запуска и логика проверки магазина
└── main.go         # Точка входа
```

## Как работает

1. При старте загружается `.env` из текущей рабочей директории.
2. Создаётся подключение к MySQL (параметры берутся из env, выполняется `Ping`).
3. Инициализируется VK notifier.
4. `scheduler` запускает проверку магазина:
   - в режиме `once` — одна проверка и завершение;
   - в режиме `continuous` — проверка сразу при старте, затем пауза на `SCHEDULER_INTERVAL` минут и повтор.
5. Во время проверки:
   - загружается HTML по `SHOP_01_NEW_PRODUCTS_URL`;
   - парсятся карточки товаров из каталога;
   - из БД выбираются уже существующие `product_id`;
   - в таблицу `products` сохраняются только новые товары;
   - при наличии новых товаров отправляется уведомление в VK (сообщения разбиваются батчами по 10 товаров).

## Требования

- Установленный Go.
- Доступная MySQL-база данных.
- Файл `.env` в корне проекта.
- VK access token и параметры API для отправки сообщений.

## Переменные окружения

Приложение читает конфигурацию из `.env`:

| Переменная | Назначение |
|---|---|
| `DB_HOST` | Хост MySQL |
| `DB_PORT` | Порт MySQL |
| `DB_USER` | Пользователь MySQL |
| `DB_PASSWORD` | Пароль MySQL |
| `DB_NAME` | Имя базы данных |
| `SCHEDULER_MODE` | Режим запуска: `once` или `continuous` |
| `SCHEDULER_INTERVAL` | Интервал проверки в минутах, используется при `continuous` |
| `SHOP_01_CODE` | Код магазина (используется в логах и сохраняется в поле `shop_code`) |
| `SHOP_01_URL` | Базовый URL магазина, используется для сборки ссылок на товар/изображение |
| `SHOP_01_NEW_PRODUCTS_URL` | URL страницы каталога для парсинга |
| `VK_USER_ID` | peer/user ID получателя сообщений |
| `VK_ACCESS_TOKEN` | Токен доступа VK |
| `VK_API_VERSION` | Версия VK API |
| `VK_API_URL` | Базовый URL VK API, например `https://api.vk.com/method/` |

Пример `.env`:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=product_monitor

SCHEDULER_MODE=continuous
SCHEDULER_INTERVAL=30

SHOP_01_CODE=shop_01
SHOP_01_URL=https://example.com
SHOP_01_NEW_PRODUCTS_URL=https://example.com/catalog/

VK_USER_ID=123456
VK_ACCESS_TOKEN=your_token
VK_API_VERSION=5.199
VK_API_URL=https://api.vk.com/method/
```

## База данных

В репозитории нет SQL-миграций, требуется таблица `products` со следующими полями:

- `id`
- `product_id`
- `name`
- `shop_code`
- `image`
- `price`
- `url`
- `created_at`

Примерная схема:

```sql
CREATE TABLE products (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  product_id VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  shop_code VARCHAR(64) NOT NULL,
  image TEXT NULL,
  price DECIMAL(10,2) NOT NULL DEFAULT 0,
  url TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_products_shop_product (shop_code, product_id)
);
```

> Схема приведена как ориентир по текущему коду; при необходимости адаптируйте типы и индексы под свою БД.

## Запуск

Установите зависимости и запустите приложение из корня проекта:

```bash
go mod download
go run .
```

Сборка бинарника:

```bash
go build -o app .
```

## Лицензия

Проект распространяется по лицензии [MIT](LICENSE).

Copyright (c) 2026 [Tao309](https://github.com/Tao309).
