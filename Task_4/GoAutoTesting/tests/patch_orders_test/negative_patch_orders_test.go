package test

import (
	"fmt"
	"goautotesting/internal/client"
	"goautotesting/internal/config"
	"goautotesting/internal/data"
	"goautotesting/internal/testutil"
	"math"
	"net/http"
	"strconv"
	"testing"

	allure "github.com/allure-framework/allure-go/commons/gotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Негативные сценарии для ручки PATCH /orders/{id}/status
// Корректный путь: CREATED -> PAID -> COOKING -> OUT_FOR_DELIVERY -> DELIVERED
// 1) Изменение статуса самого на себя (CREATED -> CREATED и т.п) -> код 409
// 2) "Перескоки" (CREATED -> COOKING; CREATED -> OUT_FOR_DELIVERY; CREATED -> DELIVERED и т.п) -> код 409
// 3) Возвраты (COOKING -> CREATED; DELIVERED -> CREATED и т.п) -> код 409
// 4) Переход на несуществующий статус -> код 400
func TestPatchTransitionNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Негативные проверки при изменении статуса", func(a *allure.Context) {
		a.Parameter("BaseURL", cfg.BaseURL)
		apiClient := client.NewClient(a, cfg.BaseURL, cfg.Timeout)

		factory := data.NewFactory()
		a.Parameter("Seed", fmt.Sprintf("%d", factory.Seed()))

		type substep struct {
			name        string
			statusInit  string
			statusFinal string
		}

		transition := func(statusInit, statusFinal string, expectedCode int) {
			order := testutil.GetOrderWithStatus(a, statusInit, factory, apiClient)

			resp := apiClient.RawPatchOrder(order.ID, statusFinal)
			assert.Equal(a, expectedCode, resp.Code)

			// После отклонённого PATCH заказ должен остаться в исходном статусе!
			saved := apiClient.GetOrder(order.ID)
			assert.Equal(a, statusInit, saved.Status)

			if index, ok := data.StatusesToIndex[saved.Status]; ok && index < data.FirstNotCancelled {
				apiClient.RemoveOrder(order.ID, "cleanup")
			}
		}

		cases := []struct {
			name         string
			expectedCode int
			steps        []substep
		}{
			{
				name:         "Изменение статуса самого на себя",
				expectedCode: http.StatusConflict,
				steps: []substep{
					{"CREATED -> CREATED", "CREATED", "CREATED"},
					{"PAID -> PAID", "PAID", "PAID"},
					{"COOKING -> COOKING", "COOKING", "COOKING"},
					{"OUT_FOR_DELIVERY -> OUT_FOR_DELIVERY", "OUT_FOR_DELIVERY", "OUT_FOR_DELIVERY"},
					{"DELIVERED -> DELIVERED", "DELIVERED", "DELIVERED"},
				},
			},
			{
				name:         "Перескоки через статусы",
				expectedCode: http.StatusConflict,
				steps: []substep{
					{"CREATED -> COOKING", "CREATED", "COOKING"},
					{"CREATED -> OUT_FOR_DELIVERY", "CREATED", "OUT_FOR_DELIVERY"},
					{"CREATED -> DELIVERED", "CREATED", "DELIVERED"},
					{"PAID -> OUT_FOR_DELIVERY", "PAID", "OUT_FOR_DELIVERY"},
					{"PAID -> DELIVERED", "PAID", "DELIVERED"},
					{"COOKING -> DELIVERED", "COOKING", "DELIVERED"},
				},
			},
			{
				name:         "Возвраты к предыдущим статусам",
				expectedCode: http.StatusConflict,
				steps: []substep{
					{"PAID -> CREATED", "PAID", "CREATED"},
					{"COOKING -> CREATED", "COOKING", "CREATED"},
					{"COOKING -> PAID", "COOKING", "PAID"},
					{"OUT_FOR_DELIVERY -> CREATED", "OUT_FOR_DELIVERY", "CREATED"},
					{"OUT_FOR_DELIVERY -> PAID", "OUT_FOR_DELIVERY", "PAID"},
					{"OUT_FOR_DELIVERY -> COOKING", "OUT_FOR_DELIVERY", "COOKING"},
					{"DELIVERED -> CREATED", "DELIVERED", "CREATED"},
					{"DELIVERED -> PAID", "DELIVERED", "PAID"},
					{"DELIVERED -> COOKING", "DELIVERED", "COOKING"},
					{"DELIVERED -> OUT_FOR_DELIVERY", "DELIVERED", "OUT_FOR_DELIVERY"},
				},
			},
			{
				name:         "Переход на несуществующий статус",
				expectedCode: http.StatusBadRequest,
				steps: []substep{
					{"CREATED -> UNKNOWN", "CREATED", factory.GenerateWord()},
					{"PAID -> UNKNOWN", "PAID", factory.GenerateWord()},
					{"COOKING -> UNKNOWN", "COOKING", factory.GenerateWord()},
					{"OUT_FOR_DELIVERY -> UNKNOWN", "OUT_FOR_DELIVERY", factory.GenerateWord()},
					{"DELIVERED -> UNKNOWN", "DELIVERED", factory.GenerateWord()},
				},
			},
		}

		for _, block := range cases {
			a.Step(block.name, func(a *allure.Context) {
				for _, tc := range block.steps {
					a.Step(tc.name, func(a *allure.Context) {
						transition(tc.statusInit, tc.statusFinal, block.expectedCode)
					})
				}
			})
		}
	})
}

// Как в тесте на GET /orders/{id} подадим ID, не являющийся UUID, ожидая код 400, и подадим
// произвольный UUID, не соответствующий никакому заказу, ожидая 404
func TestPatchOrderNegativeUUID(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Изменение статуса заказа по некорректному ID", func(a *allure.Context) {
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
				resp := apiClient.RawPatchOrder(tc.id, "PAID")
				assert.Equal(a, tc.expectedCode, resp.Code)
			})
		}
	})
}
