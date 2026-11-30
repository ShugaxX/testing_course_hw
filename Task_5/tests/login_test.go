package tests

import (
	"gowebtesting/internal/pages"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/allure-framework/allure-go/testify/require"
)

// При входе с именем "Ivan" (или именем из пробелов) и правильным паролем "pwd" проверяются
// приветствие "Welcome, Ivan! (или "Welcome, !")" и кнопка "Log Out". После выхода проверяются сообщение "User logged out." и кнопка "Log In"
func TestLoginLogout(t *testing.T) {
	cases := []struct {
		name     string
		username string
	}{
		{name: "Обычное имя", username: "Ivan"},
		{name: "Имя из пробелов", username: "   "},
	}

	for _, tc := range cases {
		allure.Test(t, "Sample App — "+tc.name, func(a *allure.Context) {
			page, finish := setupPage(a)
			defer finish()
			login := pages.NewLoginPage(page)

			a.Step("Войти с правильным паролем", func(a *allure.Context) {
				require.NoError(a, login.Open())
				require.NoError(a, login.Login(tc.username, "pwd"))
				require.Error(a, expect.Locator(login.Status).ToBeVisible())
				require.NoError(a, expect.Locator(login.Status).ToHaveText("Welcome, "+tc.username+"!"))
				require.NoError(a, expect.Locator(login.LogOutButton).ToBeVisible())
			})

			a.Step("Выйти и проверить возврат к форме входа", func(a *allure.Context) {
				require.NoError(a, login.Logout())
				require.NoError(a, expect.Locator(login.Status).ToBeVisible())
				require.NoError(a, expect.Locator(login.Status).ToHaveText("User logged out."))
				require.NoError(a, expect.Locator(login.LogInButton).ToBeVisible())
			})
		})
	}
}

// Отдельно проверяются неверный пароль, пустое имя, пустой пароль и оба пустых поля
// Во всех четырёх случаях должны быть видны сообщение `Invalid username/password` и кнопка входа
func TestLoginNegative(t *testing.T) {
	cases := []struct {
		name     string
		username string
		password string
	}{
		{name: "Неверный пароль", username: "Ivan", password: "wrong"},
		{name: "Пустое имя", username: "", password: "pwd"},
		{name: "Пустой пароль", username: "Ivan", password: ""},
		{name: "Оба поля пустые", username: "", password: ""},
	}

	for _, tc := range cases {
		allure.Test(t, "Sample App — "+tc.name, func(a *allure.Context) {
			page, finish := setupPage(a)
			defer finish()
			login := pages.NewLoginPage(page)

			a.Step("Отправить форму входа", func(a *allure.Context) {
				require.NoError(a, login.Open())
				require.NoError(a, login.Login(tc.username, tc.password))
			})

			a.Step("Проверить отказ во входе", func(a *allure.Context) {
				require.NoError(a, expect.Locator(login.Status).ToBeVisible())
				require.NoError(a, expect.Locator(login.Status).ToHaveText("Invalid username/password"))
				require.NoError(a, expect.Locator(login.LogInButton).ToBeVisible())
			})
		})
	}
}
