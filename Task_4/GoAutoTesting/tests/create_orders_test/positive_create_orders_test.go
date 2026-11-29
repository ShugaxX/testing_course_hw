package tests

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"goautotesting/internal/testutil"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Проверка корректности получаемых после создания заказа данных:
// 1) SMALL — 8,00 EUR, MEDIUM — 10,00 EUR, LARGE — 12,00 EUR
// 2) Цены должны корректно складываться
// 3) Статус должен быть CREATED
// 4) Если postcode начинается с 10/11, то deliveryZone = "CENTER", иначе "OUTSKIRTS"
// 5) Корректно должен обрабатываться случай частного дома (Apartment отсутсутствует)
// Все поля друг от друга независимы, попарное тестирование проверять смысла нет - проверим 4 кейса
func TestCreateOrderPositive(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Позитивные проверки при создании заказа", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			mutate func(req *client.CreateOrderRequest)
		}{
			{
				name: "Размер: SMALL; Индекс: CENTER",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Qty = 1
					req.Items[0].Size = "SMALL"
					req.Address.Postcode = "1010"
				},
			},
			{
				name: "Размер: MEDIUM; Индекс: CENTER",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Qty = 1
					req.Items[0].Size = "MEDIUM"
					req.Address.Postcode = "1110"
				},
			},
			{
				name: "Размер: LARGE; Индекс: CENTER",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Qty = 1
					req.Items[0].Size = "LARGE"
					req.Address.Postcode = "10365"
				},
			},
			{
				name: "Три пиццы; Частный дом; Индекс: OUTSKIRTS",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items = factory.GeneratePizzaBundle(3)
					for i := range req.Items {
						req.Items[i].Qty = 1
					}

					req.Address.Postcode = "910"
					req.Address.Apartment = ""
				},
			},
			{
				name:   "Случайные валидные данные",
				mutate: nil,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					// Для каждого из сценариев нам нужно проверить, что заказ корректно создался

					req := factory.GenerateOrderRequest(1)

					if tc.mutate != nil {
						tc.mutate(&req)
					}

					resp := apiClient.CreateOrder(req)
					id := resp.ID

					// Проверим цены
					expectSum := 0
					for _, item := range req.Items {
						expectSum += testutil.Prices[item.Size] * int(item.Qty)
					}
					assert.Equal(a.T(), float64(expectSum), resp.TotalAmount)

					// Проверим deliveryZone
					assert.Equal(a.T(), testutil.ExpectedZone(req.Address.Postcode), resp.DeliveryZone)

					// Проверим статус "CREATED"
					assert.Equal(a.T(), "CREATED", resp.Status)

					// Проверим, что заказ сохранился в базе данных и что возвращается то же, что имеем
					respGetOrder := apiClient.GetOrder(id)
					assert.Equal(a.T(), respGetOrder, resp)

					// Удаляем заказ
					apiClient.RemoveOrder(id, "cleanup")
				})
			})
		}

	})
}
