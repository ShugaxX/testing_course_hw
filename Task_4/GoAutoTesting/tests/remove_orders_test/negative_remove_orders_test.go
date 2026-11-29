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

// Полное удаление из OUT_FOR_DELIVERY, DELIVERED с корректной причиной -> 409
func TestRemoveOrderStatusNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Полное удаление заказа из запрещённого статуса", func(a *allure.Context) {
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
			a.Step("Полное удаление из "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

						resp := apiClient.RawRemoveOrder(order.ID, tc.reason)
						assert.Equal(a, http.StatusConflict, resp.Code)

						// После отказа заказ должен сохраниться без изменений
						saved := apiClient.GetOrder(order.ID)
						assert.Equal(a, order, saved)
					})
				}
			})
		}
	})
}

// Полное удаление отменённого заказа с другой причиной -> 409
// Заказ и первоначальная причина должны сохраниться
func TestRemoveOrderCancelledReasonNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Полное удаление отменённого заказа с другой причиной", func(a *allure.Context) {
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

				a.Step("Полное удаление с другой причиной", func(a *allure.Context) {
					resp := apiClient.RawRemoveOrder(order.ID, otherReason)
					assert.Equal(a, http.StatusConflict, resp.Code)

					saved := apiClient.GetOrder(order.ID)
					assert.Equal(a, expected, saved)
				})

				a.Step("Полное удаление с первоначальной причиной", func(a *allure.Context) {
					resp := apiClient.RawRemoveOrder(order.ID, reason)
					assert.Equal(a, http.StatusNoContent, resp.Code)
				})
			})
		}
	})
}

// Некорректная причина -> 400 во всех статусах
func TestRemoveOrderReasonNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Полное удаление заказа с некорректной причиной", func(a *allure.Context) {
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

		statuses := append(data.Statuses, "CANCELLED")

		for _, statusInit := range statuses {
			a.Step("Первоначальный статус "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						statusPrepare := statusInit
						if statusInit == "CANCELLED" {
							statusPrepare = "CREATED"
						}

						order := testutil.GetOrderWithStatus(a, statusPrepare, factory, apiClient)

						if statusInit == "CANCELLED" {
							apiClient.DeleteOrder(order.ID, "cleanup")
							order = apiClient.GetOrder(order.ID)
							assert.Equal(a, "CANCELLED", order.Status)
							assert.Equal(a, "cleanup", order.CancellationReason)
						}

						resp := apiClient.RawRemoveOrder(order.ID, tc.reason)
						assert.Equal(a, http.StatusBadRequest, resp.Code)

						saved := apiClient.GetOrder(order.ID)
						assert.Equal(a, order, saved)

						if index, ok := data.StatusesToIndex[saved.Status]; (ok && index < data.FirstNotCancelled) || saved.Status == "CANCELLED" {
							reason := "cleanup"
							if saved.Status == "CANCELLED" {
								reason = saved.CancellationReason
							}

							cleanup := apiClient.RawRemoveOrder(order.ID, reason)
							assert.Equal(a, http.StatusNoContent, cleanup.Code)
						}
					})
				}
			})
		}
	})
}

// Повторное полное удаление с корректной причиной -> 404
func TestRemoveOrderRepeatNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Повторное полное удаление заказа", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		cases := []struct {
			name         string
			cancelBefore bool
		}{
			{
				name:         "Повторное удаление заказа из исходного статуса",
				cancelBefore: false,
			},
			{
				name:         "Повторное удаление ранее отменённого заказа",
				cancelBefore: true,
			},
		}

		for _, statusInit := range data.Statuses[:data.FirstNotCancelled] {
			a.Step("Первоначальный статус "+statusInit, func(a *allure.Context) {
				for _, tc := range cases {
					a.Step(tc.name, func(a *allure.Context) {
						order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)
						reason := factory.GenerateReason()

						if tc.cancelBefore {
							apiClient.DeleteOrder(order.ID, reason)
						}

						first := apiClient.RawRemoveOrder(order.ID, reason)
						assert.Equal(a, http.StatusNoContent, first.Code)

						repeated := apiClient.RawRemoveOrder(order.ID, reason)
						assert.Equal(a, http.StatusNotFound, repeated.Code)

						saved := apiClient.RawGetOrder(order.ID)
						assert.Equal(a, http.StatusNotFound, saved.Code)
					})
				}
			})
		}
	})
}

// Некорректный UUID -> 400
// Корректный UUID отсутствующего заказа -> 404
func TestRemoveOrderNegativeUUID(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Полное удаление заказа по некорректному ID", func(a *allure.Context) {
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
				resp := apiClient.RawRemoveOrder(tc.id, factory.GenerateReason())
				assert.Equal(a, tc.expectedCode, resp.Code)
			})
		}
	})
}
