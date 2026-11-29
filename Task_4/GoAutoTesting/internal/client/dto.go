package client

// В соответствии с Swagger

type AddressDTO struct {
	City      string `json:"city"`
	Street    string `json:"street"`
	House     string `json:"house"`
	Apartment string `json:"apartment,omitempty"`
	Postcode  string `json:"postcode"`
}

type CreateOrderRequest struct {
	Address AddressDTO     `json:"address"`
	Items   []PizzaItemDto `json:"items"`
}

type PizzaItemDto struct {
	Name string `json:"name"`
	Size string `json:"size"`
	Qty  int32  `json:"qty"`
}

type OrderResponse struct {
	ID                 string         `json:"id"`
	Address            AddressDTO     `json:"address"`
	Items              []PizzaItemDto `json:"items"`
	Status             string         `json:"status"`
	TotalAmount        float64        `json:"totalAmount"`
	Currency           string         `json:"currency"`
	DeliveryZone       string         `json:"deliveryZone"`
	CancellationReason string         `json:"cancellationReason"`
}

type ChangeStatusRequest struct {
	Status string `json:"status"`
}

type OrderSummaryResponse struct {
	ID           string  `json:"id"`
	Status       string  `json:"status"`
	TotalAmount  float64 `json:"totalAmount"`
	Currency     string  `json:"currency"`
	DeliveryZone string  `json:"deliveryZone"`
}
