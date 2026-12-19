# Front-end part

## Документация API (Swagger)

Спецификация OpenAPI 3.0 для бэкенда лежит в `docs/swagger/openapi.yaml` (94 операции)
и встроена в бинарник. Интерактивный Swagger UI поднимается вместе с сервером:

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

Демо-логины: `teacher@example.com`, `instructor@example.com`,
`mechanic@example.com` (пароль `staff12345`) и `a.smirnov2004@example.com`
(пароль `12345678`). Набор готовых запросов для JetBrains HTTP Client — в
`requests.http`.

## Реализованные блоки

### Посещаемость, результаты и экзамены (14 методов)

* `PUT /api/v1/lessons/{kind}/{id}/attendance` — преподаватель отмечает лекцию,
  инструктор — вождение; повторная отметка обновляет запись.
* `POST/PUT/DELETE /api/v1/results` — результаты обучения, которые сразу видны
  учащемуся в `/students/me/results` (раньше там были только данные seed).
* `POST/PUT/DELETE /api/v1/exams` — администратор организует экзамены.
* `POST /api/v1/exams/{id}/results` — итог экзамена; повторный вызов после
  провала создаёт пересдачу (`attemptNo` 2, 3, …), после сдачи — `409 ALREADY_PASSED`.
  Преподаватель вносит `internal_theory`, инструктор — `internal_practical`,
  администратор — любой вид.

### Уведомления и журнал действий (7 методов)

* `/api/v1/notifications` — уведомления доступны всем ролям (персональные и
  рассылка по роли); создание — только `admin`/`hr`.
* `/api/v1/audit-log` — только администратор. `middleware.Audit` записывает
  каждый успешный POST/PUT/DELETE, не сохраняя тела запросов (там пароли).

### Материалы и автомобили (8 методов)

* `/api/v1/materials` — остатки, пороги `lowStock`; добавление/редактирование — admin.
* `/api/v1/material-usage` — инструктор и механик списывают расход; списание и
  уменьшение остатка идут в одной транзакции, при нехватке — `400`.
* `GET /api/v1/materials/report` — отчёт механика по остаткам и расходу.
* `GET /api/v1/vehicles/utilization` — загрузка и доступность автомобилей.

## Тесты

```bash
go test ./...
```

Интеграционные тесты новых блоков работают на in-memory SQLite и прогоняют
миграции: отметки посещаемости, пересдачи экзамена, транзакционное списание
материала и раздачу уведомлений.
