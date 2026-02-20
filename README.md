URL Shortener API 🚀
Простой сервис для сокращения ссылок на Go с использованием PostgreSQL для хранения и Redis для кеширования.

🛠 Стек технологий
Language: Go 1.22+

Database: PostgreSQL (основное хранилище)

Cache: Redis (ускорение переходов)

Libraries: go-redis, pq (драйвер Postgres), godotenv.

🚀 Запуск проекта
1. Окружение (Docker)
Запустите базы данных через Docker Desktop:

Bash
docker run --name url_postgres -e POSTGRES_PASSWORD=your_pass -p 5432:5432 -d postgres
docker run --name url_redis -p 6379:6379 -d redis
2. Запуск сервера
Из корня проекта выполните:

Bash
go run app/main.go
Сервер запустится на http://localhost:8080.

📡 API Эндпоинты
1. Сокращение ссылки
POST /shorten

Body (JSON): ```json
{ "url": "https://google.com" }

Response: Возвращает короткую ссылку (сохраняется в Postgres).

2. Переход по ссылке (Redirect)
GET /{shortCode}

Ищет ссылку в Redis.

Если в кеше нет — берет из Postgres и сохраняет в Redis.

Выполняет редирект (HTTP 301).

🔍 Проверка кеширования (Redis)
Чтобы убедиться, что данные попали в Redis:

Создайте ссылку через POST.

Перейдите по ней через GET (в браузере или Postman).

Проверьте содержимое Redis в терминале:

Bash
docker exec -it url_redis redis-cli
KEYS *
📂 Структура проекта
app/main.go — точка входа и инициализация зависимостей.

internal/handler/ — HTTP логика (Shorten, Redirect).

internal/service/ — бизнес-логика и генерация кодов (Base62).

internal/repo/ — работа с БД и кешем.


to do 
push to github
