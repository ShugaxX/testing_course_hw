# UI-автотесты на Go

Тесты запускают Chromium через Playwright Go. Allure сохраняет шаги, результаты проверок и скриншот страницы при падении

## Запуск

```bash
go mod tidy
go run github.com/mxschmitt/playwright-go/cmd/playwright install chromium

export ALLURE_RESULTS_DIR="$PWD/tests/allure-results"
mkdir -p "$ALLURE_RESULTS_DIR"

go test -v -count=1 ./tests

allure generate "$ALLURE_RESULTS_DIR" --clean -o ./tests/allure-report
allure open ./tests/allure-report
```


## Сценарии

- **[Sample App](http://www.uitestingplayground.com/sampleapp)** При входе с именем `Ivan` (или именем из пробелов) и паролем `pwd` проверяются приветствие `Welcome, Ivan!` (или `Welcome, !`) и кнопка `Log Out`. После выхода проверяются сообщение `User logged out.` и кнопка `Log In`. Отдельно проверяются неверный пароль, пустое имя, пустой пароль и оба пустых поля. Во всех четырёх случаях видны сообщение `Invalid username/password` и кнопка входа

- **[AJAX Data](http://www.uitestingplayground.com/ajax)** До нажатия кнопки надписи с результатом нет. После нажатия тест ждёт её появления до 30 секунд, проверяет текст `Data loaded with AJAX get request.` и нажимает на надпись

- **[Dynamic Table](http://www.uitestingplayground.com/dynamictable)** Тест находит столбец `CPU` и строку `Chrome`. Он проверяет формат процента в ячейке и сравнивает его с подписью `Chrome CPU: ...`. После перезагрузки тест повторяет поиск и сравнение по данным новой страницы

## Отчёт Allure

![Результат 1](./img/result1.png)
![Результат 2](./img/result2.png)

Чтобы проверить как отрабатывает автоматический скриншот экрана при неудачном тесте, добавим искусственный провал теста, поменяв третий `require.NoError` в `login_test.go` на `require.Error` и прогоним тесты вновь:

![Автоматический скриншот при ошибке](./img/autoscreenshot.png)

## Структура

- [internal/pages](internal/pages) — три Page Object. Здесь находятся локаторы формы, результата AJAX и таблицы, а также методы входа, выхода, загрузки данных и чтения CPU

- [tests/login_test.go](tests/login_test.go), [tests/ajax_test.go](tests/ajax_test.go), [tests/dynamictable_test.go](tests/dynamictable_test.go) — действия пользователя и ожидаемые результаты

- [tests/helper_test.go](tests/helper_test.go) — один браузер на пакет, новый `BrowserContext` и вкладка на каждый сценарий. Если проверка упала, снимок экрана прикладывается к Allure