package tests

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"goautotesting/internal/testutil"
	"math"
	"net/http"
	"strconv"
	"strings"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Негативные сценарии работы DELETE /orders/{id}
// 1) Удаление из OUT_FOR_DELIVERY, DELIVERED с корректной причиной (1-1000 символов) -> 409
// 2) Повторное удаление из CREATED, PAID, COOKING с другой причиной
// 3) Удаление из CREATED, PAID, COOKING с некорректной причиной (больше 1000 символов или 0)
// 4) Удаление из OUT_FOR_DELIVERY, DELIVERED с некорректной причиной
// 5) Некорректный ID/UUID как в раннее написанных тестах

func TestDeleteOrderStatusNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Отмена заказа из запрещённого статуса", func(a *allure.Context) {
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

		for _, statusInit := range data.Statuses[data.FirstNotCancelled:] {
			a.Step("Отмена из "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

						resp := apiClient.RawDeleteOrder(order.ID, tc.reason)
						assert.Equal(a, http.StatusConflict, resp.Code)

						saved := apiClient.GetOrder(order.ID)
						assert.Equal(a, order, saved)
					})
				}
			})
		}
	})
}

func TestDeleteOrderRepeatNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Повторная отмена заказа с другой причиной", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		for _, statusInit := range data.Statuses[:data.FirstNotCancelled] {
			a.Step("Первоначальный статус "+statusInit, func(a *allure.Context) {
				order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

				reason := "Первоначальная причина"
				otherReason := "Другая причина"

				expected := order
				expected.Status = "CANCELLED"
				expected.CancellationReason = reason

				a.Step("Первичная отмена", func(a *allure.Context) {
					apiClient.DeleteOrder(order.ID, reason)

					saved := apiClient.GetOrder(order.ID)
					assert.Equal(a, expected, saved)
				})

				a.Step("Повторная отмена с другой причиной", func(a *allure.Context) {
					resp := apiClient.RawDeleteOrder(order.ID, otherReason)
					assert.Equal(a, http.StatusConflict, resp.Code)

					saved := apiClient.GetOrder(order.ID)
					assert.Equal(a, expected, saved)
				})
			})
		}
	})
}

func TestDeleteOrderReasonNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Отмена заказа с некорректной причиной", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name   string
			reason string
		}{
			{
				name:   "Пустая причина",
				reason: "",
			},
			{
				name:   "Причина из 1001 символа",
				reason: strings.Repeat("a", 1001),
			},
			{
				name:   "Причина из пробелов",
				reason: factory.GenerateStringSpaces(),
			},
		}

		for _, statusInit := range data.Statuses {
			a.Step("Первоначальный статус "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

						resp := apiClient.RawDeleteOrder(order.ID, tc.reason)
						assert.Equal(a, http.StatusBadRequest, resp.Code)

						saved := apiClient.GetOrder(order.ID)
						assert.Equal(a, order, saved)

						if index, ok := data.StatusesToIndex[saved.Status]; ok && index < data.FirstNotCancelled {
							apiClient.DeleteOrder(order.ID, "cleanup")
						}
					})
				}
			})
		}
	})
}

func TestDeleteOrderNegativeUUID(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Отмена заказа по некорректному ID", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name         string
			id           string
			expectedCode int
		}{
			{
				name:         "Нулевой ID",
				id:           strconv.Itoa(0),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Отрицательный числовой ID",
				id:           strconv.Itoa(factory.GenerateInt(-math.MaxInt, -1)),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Положительный числовой ID",
				id:           strconv.Itoa(factory.GenerateInt(1, math.MaxInt)),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Произвольное слово в качестве ID",
				id:           factory.GenerateWord(),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Пробелы вместо ID",
				id:           factory.GenerateStringSpaces(),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "UUID с недопустимыми символами",
				id:           "zzzzzzzz-e89b-12d3-a456-426614174000",
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "UUID без дефисов",
				id:           "123e4567e89b12d3a456426614174000",
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Произвольный UUID отсутствующего заказа",
				id:           factory.GenerateUUID(),
				expectedCode: http.StatusNotFound,
			},
		}

		for _, tc := range cases {
			a.Step(tc.name, func(a *allure.Context) {
				resp := apiClient.RawDeleteOrder(tc.id, factory.GenerateReason())
				assert.Equal(a, tc.expectedCode, resp.Code)
			})
		}
	})
}
