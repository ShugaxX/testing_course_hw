package tests

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"testing"

	"github.com/stretchr/testify/require"

	allure "github.com/allure-framework/allure-go/commons/gotest"
)

// Happy path - заведомо валидные данные
func TestOrderLifecycle(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Тест жизненного цикла заказа", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		// В случае чего сможем воспроизвести
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		var id string

		a.Step("Создать заказ", func(a *allure.Context) {
			req := factory.GenerateOrderRequest(3)
			resp := apiClient.CreateOrder(req)
			id = resp.ID
		})

		a.Step("Прочитать заказ", func(a *allure.Context) {
			resp := apiClient.GetOrder(id)
			require.Equal(a.T(), "CREATED", resp.Status)
		})

		a.Step("Удалить заказ", func(a *allure.Context) {
			apiClient.RemoveOrder(id, "cleanup")
		})
	})
}
