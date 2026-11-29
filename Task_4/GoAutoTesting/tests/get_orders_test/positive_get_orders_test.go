package test

import (
	"encoding/json"
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"slices"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Добавим случайное (от 1 - 100) число заказов и проверим, что они присутствуют в ответе от GET /orders
func TestGetPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Получение всех заказов", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		// Генерируем случайное число валидных заказов
		orders := factory.GenerateOrderRequests(factory.GenerateInt(1, 100))
		ids := make([]string, 0, len(orders))

		// Сохраняем их ID
		for _, order := range orders {
			resp := apiClient.CreateOrder(order)
			id := resp.ID
			ids = append(ids, id)
			defer apiClient.RemoveOrder(id, "cleanup")
		}

		// Получаем заказы из БД
		b, err := json.Marshal(apiClient.GetOrders())
		require.NoError(a.T(), err)

		var got []client.OrderSummaryResponse
		require.NoError(a.T(), json.Unmarshal(b, &got))

		for _, id := range ids {
			assert.True(a.T(), slices.ContainsFunc(got, func(item client.OrderSummaryResponse) bool {
				return item.ID == id
			}), "Заказ %s отсутствует в списке", id)
		}

	})
}
