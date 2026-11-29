// tests/delete_orders_test/positive_delete_orders_test.go
package tests

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"goautotesting/internal/testutil"
	"net/http"
	"strings"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Позитивные сценарии работы DELETE /orders/{id}
// Переводит заказ в CANCELLED, сохраняя причину и историю. Разрешено для CREATED, PAID и COOKING. Повторная отмена с той же причиной возвращает 204
// Корректная причина состоит из 1-1000 символов
// 1) Удаление из CREATED, PAID, COOKING -> проверка кода 204, запрос заказа по ID и проверка CANCELLED
// 2) Повторное удаление из CREATED, PAID, COOKING с прежней причиной
func TestDeleteOrderPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Позитивные проверки при отмене заказа", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			reason string
		}{
			{
				name:   "Случайная корректная причина",
				reason: factory.GenerateReason(),
			},
			{
				name:   "Причина из одного символа",
				reason: "a",
			},
			{
				name:   "Причина из 1000 символов",
				reason: strings.Repeat("a", 1000),
			},
		}

		for _, statusInit := range data.Statuses[:data.FirstNotCancelled] {
			a.Step("Отмена из "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

						// После отмены должны измениться только статус и причина
						expected := order
						expected.Status = "CANCELLED"
						expected.CancellationReason = tc.reason

						a.Step("Первичная отмена", func(a *allure.Context) {
							resp := apiClient.RawDeleteOrder(order.ID, tc.reason)
							assert.Equal(a, http.StatusNoContent, resp.Code)

							saved := apiClient.GetOrder(order.ID)
							assert.Equal(a, expected, saved)
						})

						a.Step("Повторная отмена с прежней причиной", func(a *allure.Context) {
							resp := apiClient.RawDeleteOrder(order.ID, tc.reason)
							assert.Equal(a, http.StatusNoContent, resp.Code)

							saved := apiClient.GetOrder(order.ID)
							assert.Equal(a, expected, saved)
						})
					})
				}
			})
		}
	})
}
