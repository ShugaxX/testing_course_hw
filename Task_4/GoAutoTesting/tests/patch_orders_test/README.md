# Изменение статусов заказов

Проверяется `PATCH /orders/{id}/status`

## TestPatchPositive

Заказ последовательно проходит переходы:

- `CREATED -> PAID`
- `PAID -> COOKING`
- `COOKING -> OUT_FOR_DELIVERY`
- `OUT_FOR_DELIVERY -> DELIVERED`

На каждом шаге проверяются:

- Код `200`
- Совпадение ID
- Ожидаемый статус в ответе
- Совпадение остальных полей с первоначальным заказом



## TestPatchCancelledPositive

Проверяются пять переходов в `CANCELLED`:

- `CREATED -> CANCELLED` — `200`
- `PAID -> CANCELLED` — `200`
- `COOKING -> CANCELLED` — `200`
- `OUT_FOR_DELIVERY -> CANCELLED` — `409`
- `DELIVERED -> CANCELLED` — `409`




## TestPatchTransitionNegative

### Переход в тот же статус

Во всех пяти кейсах ожидается `409`:

- `CREATED -> CREATED`
- `PAID -> PAID`
- `COOKING -> COOKING`
- `OUT_FOR_DELIVERY -> OUT_FOR_DELIVERY`
- `DELIVERED -> DELIVERED`


### Перескоки

Во всех шести кейсах ожидается `409`:

- `CREATED -> COOKING`
- `CREATED -> OUT_FOR_DELIVERY`
- `CREATED -> DELIVERED`
- `PAID -> OUT_FOR_DELIVERY`
- `PAID -> DELIVERED`
- `COOKING -> DELIVERED`


### Возвраты

Во всех десяти кейсах ожидается `409`:

- `PAID -> CREATED`
- `COOKING -> CREATED`
- `COOKING -> PAID`
- `OUT_FOR_DELIVERY -> CREATED`
- `OUT_FOR_DELIVERY -> PAID`
- `OUT_FOR_DELIVERY -> COOKING`
- `DELIVERED -> CREATED`
- `DELIVERED -> PAID`
- `DELIVERED -> COOKING`
- `DELIVERED -> OUT_FOR_DELIVERY`

### Неизвестный статус

Случайное слово передаётся в качестве нового статуса из каждого состояния:

- `CREATED` — ожидается `400`
- `PAID` — ожидается `400`
- `COOKING` — ожидается `400`
- `OUT_FOR_DELIVERY` — ожидается `400`
- `DELIVERED` — ожидается `400`

После каждого отклонённого перехода заказ читается через GET. Проверяется сохранение исходного статуса

## TestPatchOrderNegativeUUID

Запрос отправляется с валидным статусом `PAID`

Для следующих ID ожидается `400`:

- Ноль
- Отрицательное число
- Положительное число
- Произвольное слово
- Строка из пробелов
- UUID с недопустимыми символами
- UUID без дефисов

Для корректного случайного UUID отсутствующего заказа ожидается `404`

## Неожиданные результаты

Пробелы вместо UUID дали `500` вместо `400`