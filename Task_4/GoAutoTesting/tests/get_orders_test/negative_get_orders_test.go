package test

import (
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
)

// Проверим, что GET /orders/{id} вернет 400 на id не являющийся UUID и
// 404 на корректный UUID, но заказа нет
func TestGetOrderNegative(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)

	allure.Test(t, "Получение заказа по некорректному ID", func(a *allure.Context) {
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
				id:           strconv.Itoa(factory.GenerateInt(math.MinInt, 0)),
				expectedCode: http.StatusBadRequest,
			},
			{
				name:         "Положительный числовой ID",
				id:           strconv.Itoa(factory.GenerateInt(0, math.MaxInt)),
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
				name:         "Произвольный UUID",
				id:           factory.GenerateUUID(),
				expectedCode: http.StatusNotFound,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				a.Step(tc.name, func(a *allure.Context) {
					resp := apiClient.RawGetOrder(tc.id)
					assert.Equal(a, tc.expectedCode, resp.Code)
				})
			})
		}

	})
}
