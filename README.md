# Сервис сокращения URL

Учебный проект: HTTP-сервис, который сокращает длинные ссылки и перенаправляет
по коротким. Данные хранятся в памяти процесса (без базы данных), пользователь
определяется по подписанной cookie (HMAC-SHA256).

## Требования

- Go 1.22 или новее.

## Запуск

```bash
go run ./cmd/shortener
```

Сервис поднимается на `:8080`; короткие ссылки строятся от базового адреса
`http://localhost:8080`.

## Тесты

```bash
go test ./...
```

## API

### `POST /api/shorten` — создать короткую ссылку

```bash
curl -i -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/some/long/path"}'
```

Ответ — `201 Created`:

```json
{"result": "http://localhost:8080/DqUsTMki"}
```

Если cookie нет или она не проходит проверку подлинности, в ответе выдаётся
новая подписанная cookie `user_id`, и ссылка привязывается к этому пользователю.

### `GET /{id}` — переход по короткой ссылке

```bash
curl -i http://localhost:8080/DqUsTMki
```

- ссылка найдена — `307 Temporary Redirect` с заголовком `Location`,
  содержащим оригинальный URL;
- идентификатор неизвестен — `404 Not Found`.

### `GET /api/user/urls` — все ссылки пользователя

```bash
curl -i -b "user_id=<значение cookie>" http://localhost:8080/api/user/urls
```

Ответ — `200 OK`:

```json
[
  {
    "short_url": "http://localhost:8080/DqUsTMki",
    "original_url": "https://example.com/some/long/path"
  }
]
```

Правила поведения:

- cookie нет или подпись не сходится — выдаётся новая cookie, ответ
  `204 No Content` (у нового пользователя ещё нет ссылок);
- cookie есть, но не содержит ID пользователя (пустое значение или неверный
  формат) — `401 Unauthorized`.

## Устройство

```
cmd/shortener/       точка входа: запуск HTTP-сервера
internal/app/        маршрутизация и HTTP-хендлеры
internal/auth/       генерация и проверка подписанной cookie
internal/storage/    in-memory хранилище ссылок (потокобезопасное)
```

Cookie `user_id` имеет формат `userID:signature`, где
`signature = hex(HMAC-SHA256(userID, secretKey))`. Подпись сверяется через
`hmac.Equal`, поэтому вручную изменённая cookie не принимается: пользователь
считается новым, и ссылки прежнего пользователя ему не доступны.
