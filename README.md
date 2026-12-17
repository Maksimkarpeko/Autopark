# Front-end part

## Документация API (Swagger)

Спецификация OpenAPI 3.0 для бэкенда лежит в `docs/swagger/openapi.yaml` и
встроена в бинарник. Интерактивный Swagger UI поднимается вместе с сервером:

```bash
go run ./cmd/seed   # один раз: демо-данные
go run ./cmd/api    # http://localhost:8080
```

* **Swagger UI:** http://localhost:8080/swagger/
* **Спецификация:** http://localhost:8080/swagger/openapi.yaml

UI работает офлайн (ассеты Swagger UI хранятся в `docs/swagger/ui`), поэтому
доступ к CDN не нужен.

### Как пользоваться

1. Вызвать `POST /api/v1/auth/login` (демо: `admin@example.com` / `admin12345`).
2. Скопировать значение поля `token` из ответа.
3. Нажать **Authorize** в Swagger UI и вставить токен (без префикса `Bearer`).
4. Вызывать нужный эндпоинт кнопкой **Try it out**.

Демо-логины: `teacher@example.com`, `instructor@example.com` (пароль
`staff12345`) и `a.smirnov2004@example.com` (пароль `12345678`). Набор
готовых запросов для JetBrains HTTP Client — в `requests.http`.
