package test

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"goautotesting/internal/testutil"
	"net/http"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// В соответствии с проектом разрешена следующая цепочка:
// CREATED -> PAID -> COOKING -> OUT_FOR_DELIVERY -> DELIVERED
func TestPatchPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Разрешенные изменения статуса заказа", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		req := factory.GenerateOrderRequest(1)
		resp := apiClient.CreateOrder(req)
		assert.Equal(t, "CREATED", resp.Status)
		id := resp.ID

		// Последовательно проведем заказ по всей цепочке,
		// проверяя на каждом шаге, что ответ присылаемый сервером отличается от прежнего только статусом
		for _, status := range data.Statuses[1:] {
			newResp := apiClient.PatchOrder(id, status)
			assert.Equal(t, status, newResp.Status)
			assert.Empty(t, cmp.Diff(resp, newResp, cmpopts.IgnoreFields(client.OrderResponse{}, "Status")))
		}
	})
}

// Проверим переходы из разных состояний в CANCELLED (При переходе из OUT_FOR_DELIVERY и DELIVERED получим 409)
func TestPatchCancelledPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Изменение статуса заказа на CANCELLED", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		orders := make([]client.OrderResponse, len(data.Statuses))
		for i := range orders {
			orders[i] = testutil.GetOrderWithStatus(a, data.Statuses[i], factory, apiClient)
		}

		for i := range len(data.Statuses) {
			order := orders[i]
			resp := apiClient.RawPatchOrder(order.ID, "CANCELLED")
			if i < data.FirstNotCancelled {
				assert.Equal(a, http.StatusOK, resp.Code)
				continue
			}
			assert.Equal(a, http.StatusConflict, resp.Code)
		}
	})
}
