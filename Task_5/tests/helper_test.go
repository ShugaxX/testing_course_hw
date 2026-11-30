package tests

import (
	"errors"
	"fmt"
	"os"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/testify/require"
	"github.com/mxschmitt/playwright-go"
)

var (
	browser playwright.Browser
	expect  = playwright.NewPlaywrightAssertions()
)

// Запустим один Chromium для всего тестового пакета
// При этом каждый сценарий получает отдельную сессию в setupPage
func TestMain(m *testing.M) {
	// Поднимаем драйвер
	pw, err := playwright.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Запускаем браузер
	browser, err = pw.Chromium.Launch()
	if err != nil {
		fmt.Fprintln(os.Stderr, errors.Join(err, pw.Stop()))
		os.Exit(1)
	}

	// Запускаем тесты
	code := m.Run()

	// После тестов закрываем браузер и останавливаем драйвер
	if err := errors.Join(browser.Close(), pw.Stop()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}

func setupPage(a *allure.Context) (playwright.Page, func()) {
	a.Helper()
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://www.uitestingplayground.com"
	}
	a.Parameter("BaseURL", baseURL)

	// Создаем изолированную сессию для теста
	ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{BaseURL: playwright.String(baseURL)})
	require.NoError(a, err)
	// После окончания теста нужно будет ее закрыть

	// Подготавливаем вкладку в рамках созданной сессии
	page, err := ctx.NewPage()
	if err != nil {
		a.Fatalf("Не удалось открыть вкладку: %v", errors.Join(err, ctx.Close()))
	}

	// Возвращаем саму вкладку для теста, а также функцию для корректного завершения сессии
	return page, func() {
		if a.T().Failed() {
			// Делаем скриншот в случае, если тест провалился
			image, err := page.Screenshot(playwright.PageScreenshotOptions{Timeout: playwright.Float(3_000)})
			if err != nil {
				a.T().Logf("Не удалось снять скриншот: %v", err)
			} else {
				a.Attachment("Страница при ошибке", image, "image/png")
			}
		}
		// Закрываем сессию
		if err := ctx.Close(); err != nil {
			a.Errorf("Не удалось закрыть контекст браузера: %v", err)
		}
	}
}
