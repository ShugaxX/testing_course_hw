package testutil

import (
	"goautotesting/internal/client"
	"goautotesting/internal/data"
	"strings"

	allure "github.com/allure-framework/allure-go/commons/gotest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var Prices = map[string]int{
	"SMALL":  8,
	"MEDIUM": 10,
	"LARGE":  12,
}

func ExpectedZone(postcode string) string {
	postcode = strings.TrimSpace(postcode)
	if strings.HasPrefix(postcode, "10") || strings.HasPrefix(postcode, "11") {
		return "CENTER"
	}
	return "OUTSKIRTS"
}

// Получить заказ с нужным статусом
func GetOrderWithStatus(a *allure.Context, status string, factory *data.Factory, apiClient *client.Client) client.OrderResponse {
	a.Helper()

	n, ok := data.StatusesToIndex[status]
	require.True(a, ok)

	req := factory.GenerateOrderRequest(1)
	resp := apiClient.CreateOrder(req)
	assert.Equal(a, "CREATED", resp.Status)
	id := resp.ID

	newResp := resp

	for i := 1; i <= n; i++ {
		newResp = apiClient.PatchOrder(id, data.Statuses[i])
		assert.Equal(a, data.Statuses[i], newResp.Status)
		assert.Empty(a, cmp.Diff(resp, newResp, cmpopts.IgnoreFields(client.OrderResponse{}, "Status")))
	}

	return newResp
}
