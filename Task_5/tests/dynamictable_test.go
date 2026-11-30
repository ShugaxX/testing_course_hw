package tests

import (
	"gowebtesting/internal/pages"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/testify/require"
)

func TestDynamicTableCPU(t *testing.T) {
	allure.Test(t, "Dynamic Table — загрузка CPU процесса Chrome", func(a *allure.Context) {
		page, finish := setupPage(a)
		defer finish()
		table := pages.NewDynamicTablePage(page)

		a.Step("Сравнить таблицу с подписью при открытии страницы", func(a *allure.Context) {
			require.NoError(a, table.Open())
			checkChromeCPU(a, table)
		})

		a.Step("Перезагрузить страницу и проверить новые данные", func(a *allure.Context) {
			require.NoError(a, table.Reload())
			checkChromeCPU(a, table)
		})
	})
}

func checkChromeCPU(a *allure.Context, table *pages.DynamicTablePage) {
	a.Helper()
	cpu, err := table.CPU("Chrome")
	require.NoError(a, err)

	a.StepParameter("CPU из таблицы", cpu)
	// Проверяем, что надпись имеет нужный формат
	require.Regexp(a, `^[0-9]+([.,][0-9]+)?%$`, cpu)

	// Проверяем совпадение надписей
	require.NoError(a, expect.Locator(table.Summary).ToBeVisible())
	require.NoError(a, expect.Locator(table.Summary).ToHaveText("Chrome CPU: "+cpu))
}
