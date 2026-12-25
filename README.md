# Система аналитики личных трат

Автор: Воробьёв Ян

Микросервисное приложение на Go для учёта трат и бюджетов. Gateway принимает HTTP-запросы, проверяет JWT и по gRPC
вызывает Ledger (PostgreSQL, Redis) и Auth (PostgreSQL). Интерфейс пользователя — Google Таблица со скриптом Apps Script.

Пример Google Таблицы и демонстрация сценария:
https://drive.google.com/drive/folders/1i4rarT3mrX5REMiLyUkyBzgQ6WpwT2At

## Запуск

```sh
cp .env.example .env
docker compose up -d --build
curl http://localhost:8080/ping
```

Миграции Goose применяются при старте. Публичный адрес Gateway выдаёт сервис `tunnel`:

```sh
docker compose logs tunnel | grep -o 'https://[a-z0-9-]*\.trycloudflare\.com' | tail -1
```

## API

Описание — [docs/openapi.yaml](docs/openapi.yaml). Все маршруты `/api/*`, кроме `/api/auth/*`, требуют JWT.

```sh
curl -X POST http://localhost:8080/api/auth/register -d '{"username":"yan","password":"secret-password"}'

TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -d '{"username":"yan","password":"secret-password"}' | sed -E 's/.*"token":"([^"]+)".*/\1/')

curl -X POST http://localhost:8080/api/budgets -H "Authorization: Bearer $TOKEN" \
  -d '{"category":"еда","limit":5000}'

curl -X POST http://localhost:8080/api/transactions -H "Authorization: Bearer $TOKEN" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}'

curl "http://localhost:8080/api/reports/summary?from=2025-09-01&to=2025-09-30" -H "Authorization: Bearer $TOKEN"

curl http://localhost:8080/api/transactions/export.csv -H "Authorization: Bearer $TOKEN" -o transactions.csv

curl -X POST http://localhost:8080/api/transactions/import -H "Authorization: Bearer $TOKEN" \
  --data-binary @transactions.csv
```

## Redis-кеш

Ledger кеширует отчёт по ключу `report:summary:<from>:<to>` и список бюджетов по ключу `budgets:all` на 30 секунд.
После двух одинаковых запросов отчёта в логе видны `report cache miss` и `report cache hit`:

```sh
docker compose logs ledger | grep cache
```

## Тесты

```sh
go test -race ./auth/... ./gateway/... ./ledger/... -coverprofile=cover.out
```

## Google Таблицы

1. Создать таблицу, открыть **Расширения → Apps Script**, вставить [sheets/Code.gs](sheets/Code.gs) и сохранить.
2. Перезагрузить таблицу, выбрать **Финансы → Создать листы**.
3. На листе «Настройки» указать в `B1` публичный адрес Gateway, в `B2` логин, в `B3` пароль.
4. Заполнить листы «Бюджеты» и «Транзакции», выбрать **Финансы → Отправить бюджеты** и **Отправить транзакции**.
5. На листе «Отчёт» указать период в `B1` и `B2`, выбрать **Финансы → Обновить отчёт**.
