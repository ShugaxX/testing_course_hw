# API-автотесты сервиса доставки пиццы

## Проверяемые маршруты

- `POST /orders` — создание заказа
- `GET /orders` — получение списка заказов
- `GET /orders/{id}` — получение отдельного заказа
- `PATCH /orders/{id}/status` — изменение статуса
- `DELETE /orders/{id}` — отмена с сохранением заказа и причины
- `DELETE /orders/{id}/remove` — полное удаление заказа

Проверяются позитивные и негативные сценарии, HTTP-коды, содержимое ответов и сохранённое состояние заказа

## Структура проекта

- `internal/client/api.go` — клиент API, методы запросов и настройка принтера Allure
- `internal/client/dto.go` — структуры запросов и ответов
- `internal/config/config.go` — формирование конфига: адрес сервиса и таймаут
- `internal/data/factory.go` — фабрика тестовых данных
- `internal/data/pizza_names.go` — названия пицц
- `internal/data/status.go` — статусы и их порядок
- `internal/testutil/orders.go` — подготовка заказа с нужным статусом, цены и определение зоны доставки
- `tests/lifecycle_test.go` — создание, чтение и отмена заказа
- `tests/create_orders_test` — создание заказов
- `tests/get_orders_test` — получение заказов
- `tests/patch_orders_test` — изменение статусов
- `tests/delete_orders_test` — отмена заказов
- `tests/remove_orders_test` — полное удаление

Перечни кейсов и результаты находятся в README соответствующих каталогов

## Запуск

Тесты создают, изменяют и удаляют заказы. Для запуска используется учебный стенд, поднимаемый через `docker compose up --build` в [TestProject](./../TestProject/)

- `BaseURL` — обязательная переменная с адресом сервиса
- `API_TIMEOUT` — таймаут HTTP-запроса. По умолчанию `5s`
- `FAKE_SEED` — необязательный seed генератора данных (для воспроизведения упавших тестов)
- `ALLURE_RESULTS_DIR` — каталог результатов Allure

Из корня репозитория:

~~~bash
go mod download

export BaseURL="http://localhost:8080"
export ALLURE_RESULTS_DIR="$PWD/tests/allure-results"

go test -v -count=1 -p=1 ./tests/...

allure generate ./tests/allure-results --clean -o ./tests/allure-report
allure open ./tests/allure-report
~~~

Можно запускать отдельные группы тестов:

~~~bash
go test -v -count=1 -p=1 ./tests/create_orders_test
go test -v -count=1 -p=1 ./tests/get_orders_test
go test -v -count=1 -p=1 ./tests/patch_orders_test
go test -v -count=1 -p=1 ./tests/delete_orders_test
go test -v -count=1 -p=1 ./tests/remove_orders_test
~~~


## Allure-отчёт

![Итоговый отчет](./img/ИтоговыйОтчет.png)

<br>

<br>

Разберем подробно какие расхождения с ожидаемой логикой произошли:

1. Из-за битого JSON (с подменой типов; просто с битыми данными) сервер падал с ошибкой 500:

![Создание заказа 1](./img/CreateOrders1.1.png)

<br>

2. Сервис не ругался на отрицальный индекс postcode, позволяя создать заказ (возвращая 201, вместо ожидаемой 400):

![Создание заказа 2](./img/CreateOrders1.2.png)

<br>

3. Во всех остальных тестах сервер падал с 500 при попытке передать вместо ID просто набор пробелов:

![1](./img/DeleteOrders.png)
![2](./img/PatchOrders.png)
![3](./img/GetOrders.png)
![4](./img/RemoveOrders.png)

<br>

В остальном сервис корректно обрабатывал все тестовые сценарии

## Библиотеки

- `testing` — запуск Go-тестов
- `github.com/gavv/httpexpect/v2` — HTTP-запросы, проверки кодов и JSON
- `github.com/stretchr/testify` — проверки через `assert` и `require`
- `github.com/allure-framework/allure-go/commons/gotest` — Allure-тесты, шаги, параметры и вложения
- `github.com/allure-framework/allure-go/testify/assert` — отображение отдельных проверок в Allure
- `github.com/brianvoe/gofakeit/v7` — генерация тестовых данных
- `github.com/tidwall/sjson` — изменение и удаление полей JSON для негативных сценариев
- `github.com/google/go-cmp/cmp` и `cmpopts` — сравнение ответов с исключением изменяемых полей