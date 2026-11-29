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

// Полное удаление из CREATED, PAID, COOKING -> 204
// Полное удаление после отмены с прежней причиной -> 204
// После удаления GET /orders/{id} -> 404
func TestRemoveOrderPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Позитивные проверки полного удаления заказа", func(a *allure.Context) {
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
			a.Step("Первоначальный статус "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						a.Step("Полное удаление из исходного статуса", func(a *allure.Context) {
							order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

							resp := apiClient.RawRemoveOrder(order.ID, tc.reason)
							assert.Equal(a, http.StatusNoContent, resp.Code)

							saved := apiClient.RawGetOrder(order.ID)
							assert.Equal(a, http.StatusNotFound, saved.Code)
						})

						a.Step("Полное удаление после отмены с прежней причиной", func(a *allure.Context) {
							order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

							apiClient.DeleteOrder(order.ID, tc.reason)

							expected := order
							expected.Status = "CANCELLED"
							expected.CancellationReason = tc.reason

							cancelled := apiClient.GetOrder(order.ID)
							assert.Equal(a, expected, cancelled)

							resp := apiClient.RawRemoveOrder(order.ID, tc.reason)
							assert.Equal(a, http.StatusNoContent, resp.Code)

							saved := apiClient.RawGetOrder(order.ID)
							assert.Equal(a, http.StatusNotFound, saved.Code)
						})
					})
				}
			})
		}
	})
}
