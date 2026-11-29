package tests

import (
	"encoding/json"
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"math"
	"net/http"
	"strconv"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	assert "github.com/allure-framework/allure-go/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/sjson"
)

// Проверка корректности получаемых ошибок при создании заказа:

// Пустые и нулевые поля
func TestCreateOrderNegativeEmptyZeroField(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Пустые поля", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			mutate func(req *client.CreateOrderRequest)
		}{
			{
				name: "Пустое поле Address",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address = client.AddressDTO{}
				},
			},
			{
				name: "Пустое поле Address.City",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.City = ""
				},
			},
			{
				name: "Пустое поле Address.Street",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.Street = ""
				},
			},
			{
				name: "Пустое поле Address.House",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.House = ""
				},
			},
			{
				name: "Пустое поле Address.Postcode",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.Postcode = ""
				},
			},
			{
				name: "Nil поле Items",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items = nil
				},
			},
			{
				name: "Пустое поле Items",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items = []client.PizzaItemDto{}
				},
			},
			{
				name: "Пустое поле Items[0].Name",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Name = ""
				},
			},
			{
				name: "Пустое поле Items[0].Size",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Size = ""
				},
			},
			{
				name: "Нулевое количество Items[0].Qty",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Qty = 0
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					req := factory.GenerateOrderRequest(1)

					if tc.mutate != nil {
						tc.mutate(&req)
					}

					resp := apiClient.RawCreateOrder(req)

					// Ожидаем код 400 (BadRequest)
					assert.Equal(a, http.StatusBadRequest, resp.Code)
				})
			})
		}

	})
}

// Поля, заполненные пробелами
func TestCreateOrderNegativeSpacesField(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Поля, заполненные случайным количеством пробелов", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			mutate func(req *client.CreateOrderRequest)
		}{
			{
				name: "Поле Address.City, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.City = factory.GenerateStringSpaces()
				},
			},
			{
				name: "Поле Address.Street, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.Street = factory.GenerateStringSpaces()
				},
			},
			{
				name: "Поле Address.House, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.House = factory.GenerateStringSpaces()
				},
			},
			{
				name: "Поле Address.Postcode, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.Postcode = factory.GenerateStringSpaces()
				},
			},
			{
				name: "Поле Items[0].Name, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Name = factory.GenerateStringSpaces()
				},
			},
			{
				name: "Поле Items[0].Size, заполненное пробелами",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Size = factory.GenerateStringSpaces()
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					req := factory.GenerateOrderRequest(1)

					if tc.mutate != nil {
						tc.mutate(&req)
					}

					resp := apiClient.RawCreateOrder(req)

					// В случае, если по какой-то причине заказ создался, не забываем его удалить
					if resp.Code == http.StatusCreated {
						defer apiClient.RemoveOrder(resp.Body["id"].(string), "cleanup")
					}

					// Ожидаем код 400 (BadRequest)
					assert.Equal(a, http.StatusBadRequest, resp.Code)
				})
			})
		}

	})
}

// Будем подавать некорректные JSON и смотреть, как отвечает сервер
// По-хорошему он должен отвечать 400, но иногда будет метать 500, что может рассматриваться
// как ошибка, на которую нужно завести баг
func TestCreateOrderNegativeNonValidJson(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Невалидный JSON", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			mutate func(body []byte) []byte
		}{
			{
				name: "Пустой JSON",
				mutate: func(body []byte) []byte {
					return []byte("")
				},
			},
			{
				name: "Битый JSON внутри address",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "address", []byte(`{"city":`))
					return b
				},
			},
			{
				name: "Битый JSON внутри items",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "items", []byte(`[{"name":`))
					return b
				},
			},
			{
				name: "Qty - произвольное слово, а не число",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetBytes(body, "items.0.qty", factory.GenerateWord())
					return b
				},
			},
			{
				name: "Address - произвольное слово",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetBytes(body, "address", factory.GenerateWord())
					return b
				},
			},
			{
				name: "Items - произвольное слово",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetBytes(body, "items", factory.GenerateWord())
					return b
				},
			},
			{
				name: "Удалено поле Address",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "address")
					return b
				},
			},
			{
				name: "Удалено поле Items",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "items")
					return b
				},
			},
			{
				name: "Удалено поле Quantity",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "items.0.qty")
					return b
				},
			},
			{
				name: "Удалено поле Size",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "items.0.size")
					return b
				},
			},
			{
				name: "Удалено поле Street",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "address.street")
					return b
				},
			},
			{
				name: "Удалено поле Postcode",
				mutate: func(body []byte) []byte {
					b, _ := sjson.DeleteBytes(body, "address.postcode")
					return b
				},
			},
			{
				name: "Поле address = null",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "address", []byte("null"))
					return b
				},
			},
			{
				name: "Поле items = null",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "items", []byte("null"))
					return b
				},
			},
			{
				name: "Поле qty = null",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "items.0.qty", []byte("null"))
					return b
				},
			},
			{
				name: "Поле street = null",
				mutate: func(body []byte) []byte {
					b, _ := sjson.SetRawBytes(body, "address.street", []byte("null"))
					return b
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					req := factory.GenerateOrderRequest(1)
					body, _ := json.Marshal(req)

					resp := apiClient.RawJsonCreateOrder(tc.mutate(body))

					if resp.Code == http.StatusCreated {
						defer apiClient.RemoveOrder(resp.Body["id"].(string), "cleanup")
					}

					// Ожидаем код 400 (BadRequest)
					assert.Equal(a, http.StatusBadRequest, resp.Code)
					// На битых полях приходит 500!
				})
			})
		}
	})
}

// Посмотрим реакцию сервера на некорректно заполненные поля (отрицательный индекс, несуществующий размер пиццы и отрицательное количество)
func TestCreateOrderNegativeNonCorrectValue(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Некорректно заполненные поля", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			mutate func(req *client.CreateOrderRequest)
		}{
			{
				name: "Отрицательный индекс",
				mutate: func(req *client.CreateOrderRequest) {
					req.Address.Postcode = strconv.Itoa(factory.GenerateInt(-math.MaxInt, 0))
				},
			},
			{
				name: "Несуществующий размер пиццы",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Size = factory.GenerateWord()
				},
			},
			{
				name: "Отрицательное qty",
				mutate: func(req *client.CreateOrderRequest) {
					req.Items[0].Qty = int32(factory.GenerateInt(-math.MaxInt32, 0))
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					req := factory.GenerateOrderRequest(1)

					if tc.mutate != nil {
						tc.mutate(&req)
					}

					resp := apiClient.RawCreateOrder(req)

					// На случай, если в результате неправильной работы создатся заказ
					if resp.Code == http.StatusCreated {
						defer apiClient.RemoveOrder(resp.Body["id"].(string), "cleanup")
					}

					// Ожидаем код 400 (BadRequest)
					assert.Equal(a, http.StatusBadRequest, resp.Code)
					// У отрицательного индекса заказ создался, это явно неправильно!
				})
			})
		}

	})
}
