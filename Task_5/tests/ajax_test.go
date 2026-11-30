package tests

import (
	"testing"

	"gowebtesting/internal/pages"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/testify/require"
	"github.com/mxschmitt/playwright-go"
)

// До нажатия кнопки надписи с результатом нет
// После нажатия тест ждёт её появления до 30 секунд, проверяет текст `Data loaded with AJAX get request.` и нажимает на надпись
func TestAJAXData(t *testing.T) {
	allure.Test(t, "AJAX Data — загрузка результата по кнопке", func(a *allure.Context) {
		page, finish := setupPage(a)
		defer finish()
		ajax := pages.NewAJAXPage(page)

		a.Step("Убедиться, что результата ещё нет, и запустить запрос", func(a *allure.Context) {
			require.NoError(a, ajax.Open())
			// Проверяем, что элементов по локатору ajax.Result на странице ноль
			require.NoError(a, expect.Locator(ajax.Result).ToHaveCount(0))
			// Кликакем по кнопке
			require.NoError(a, ajax.RequestData())
		})

		a.Step("Дождаться надписи и проверить текст ответа", func(a *allure.Context) {
			// Сервер отвечает примерно через 15 секунд. Мы будем с запасом ждать 30 секунд
			// Проверка завершится сразу после появления надписи
			require.NoError(a, expect.Locator(ajax.Result).ToBeVisible(playwright.LocatorAssertionsToBeVisibleOptions{
				Timeout: playwright.Float(30_000),
			}))
			require.NoError(a, expect.Locator(ajax.Result).ToHaveText("Data loaded with AJAX get request."))
		})

		a.Step("Нажать на загруженную надпись", func(a *allure.Context) {
			require.NoError(a, ajax.Result.Click())
		})
	})
}
