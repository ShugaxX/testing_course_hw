package data

import (
	"os"
	"strconv"
	"strings"
	"time"

	"goautotesting/internal/client"

	"github.com/brianvoe/gofakeit/v7"
)

const (
	MaxQty             = 100
	MaxHouseN          = 300
	MaxAparmentN       = 1_000
	MaxPostcode        = 1_000_000
	MaxReasonWordN     = 30
	MaxSpacesStringLen = 1_000
)

// Factory генерирует уникальные тестовые данные
type Factory struct {
	// Каждый тест создаёт свою фабрику со своим seed
	fake *gofakeit.Faker
	seed int64
}

// Если установлена переменная окружения FAKE_SEED, используется её значение
// Это позволяет воспроизвести данные, если тест упал
func NewFactory() *Factory {
	seed := time.Now().UnixNano()

	if f := os.Getenv("FAKE_SEED"); f != "" {
		fakeseed, err := strconv.ParseInt(f, 10, 64)
		if err == nil {
			seed = fakeseed
		}
	}

	return &Factory{fake: gofakeit.New(uint64(seed)), seed: seed}
}

func (f *Factory) Seed() int64 {
	return f.seed
}

func (f *Factory) GenerateAddressDTO() client.AddressDTO {
	// С вероятностью 1/10 будем оставлять Apartment = "" (частный дом) и поле благодаря omitempty
	// пропадет из JSON
	var apartment string
	if f.fake.Number(1, 10) != 1 {
		apartment = strconv.Itoa(f.fake.IntRange(1, MaxAparmentN))
	}

	return client.AddressDTO{
		City:      f.fake.City(),
		Street:    f.fake.Street(),
		House:     strconv.Itoa(f.fake.IntRange(1, MaxHouseN)),
		Apartment: apartment,
		Postcode:  strconv.Itoa(f.fake.IntRange(10, MaxPostcode)),
	}
}

func (f *Factory) GenerateQty() int32 {
	if f.fake.Number(1, 100) <= 95 {
		return int32(f.fake.IntRange(1, 10)) // 95%: обычный заказ (< 10 пицц)
	}
	return int32(f.fake.IntRange(10, MaxQty)) // 5%: выброс
}

func (f *Factory) GeneratePizzaItemDto() client.PizzaItemDto {
	return client.PizzaItemDto{
		Name: f.fake.RandomString(pizzaNames),
		Size: f.fake.RandomString([]string{"SMALL", "MEDIUM", "LARGE"}),
		Qty:  f.GenerateQty(),
	}
}

func (f *Factory) GeneratePizzaBundle(n int) []client.PizzaItemDto {
	items := make([]client.PizzaItemDto, n)
	for i := range n {
		items[i] = f.GeneratePizzaItemDto()
	}
	return items
}

// Здесь n - количество пицц
func (f *Factory) GenerateOrderRequest(n int) client.CreateOrderRequest {
	return client.CreateOrderRequest{
		Address: f.GenerateAddressDTO(),
		Items:   f.GeneratePizzaBundle(n),
	}
}

// Здесь n - количество заказов. Количество пицц = 1
func (f *Factory) GenerateOrderRequests(n int) []client.CreateOrderRequest {
	orders := make([]client.CreateOrderRequest, 0, n)
	for range n {
		orders = append(orders, f.GenerateOrderRequest(1))
	}
	return orders
}

func (f *Factory) GenerateReason() string {
	return f.fake.Sentence(f.fake.IntRange(1, MaxReasonWordN))
}

func (f *Factory) GenerateStringSpaces() string {
	return strings.Repeat(" ", f.fake.IntRange(1, MaxSpacesStringLen))
}

func (f *Factory) GenerateWord() string {
	return f.fake.Word()
}

func (f *Factory) GenerateInt(a, b int) int {
	return f.fake.IntRange(a, b)
}

func (f *Factory) GenerateUUID() string {
	return f.fake.UUID()
}
