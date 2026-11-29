package client

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gavv/httpexpect/v2"

	allure "github.com/allure-framework/allure-go/commons/gotest"
)

type allurePrinter struct {
	a *allure.Context
}

func (p allurePrinter) Request(req *http.Request) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s %s\n", req.Method, req.URL)

	if req.Body != nil {
		body, _ := io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(body))
		buf.Write(body)
	}

	p.a.Attachment("HTTP Request", buf.Bytes(), "text/plain")
}

func (p allurePrinter) Response(resp *http.Response, duration time.Duration) {
	var bodyBytes []byte
	if resp.Body != nil {
		bodyBytes, _ = io.ReadAll(resp.Body)
		resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%d %s (%s)\n\n", resp.StatusCode, resp.Status, duration)
	buf.Write(bodyBytes)

	p.a.Attachment("HTTP Response", buf.Bytes(), "text/plain")
}

type Client struct {
	e *httpexpect.Expect
}

func NewClient(a *allure.Context, baseURL string, timeout time.Duration) *Client {
	e := httpexpect.WithConfig(httpexpect.Config{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: timeout,
		},
		// Первая же ошибка останавливает тест
		Reporter: httpexpect.NewRequireReporter(a.T()),

		Printers: []httpexpect.Printer{
			allurePrinter{a: a},
		},
	})

	return &Client{e: e}
}

// CreateOrder отправляет POST-запрос на создание заказа и возвращает весь полученный JSON
func (c *Client) CreateOrder(req CreateOrderRequest) OrderResponse {

	// Формируем и отправляем запрос
	res := c.e.POST("/orders").WithJSON(req).Expect()

	// Проверяем, что получили 201
	res.Status(http.StatusCreated)

	obj := res.JSON().Object()

	// Проверяем, что id - это непустая строка (а не массив и т.п)
	obj.Value("id").String().NotEmpty()

	// Проверим, что address и items совпадают с переданными
	obj.Value("address").Object().ContainsSubset(req.Address)
	obj.Value("items").Array().IsEqual(req.Items)

	var resp OrderResponse
	res.JSON().Decode(&resp)

	return resp
}

type RawOrderResponse struct {
	Body map[string]any
	Code int
}

// В отличии от простого CreateOrder для позитивных сценариев ничего не проверяет (нужен для негативных)
func (c *Client) RawCreateOrder(req CreateOrderRequest) RawOrderResponse {
	res := c.e.POST("/orders").WithJSON(req).Expect()
	return RawOrderResponse{
		Body: res.JSON().Object().Raw(),
		Code: res.Raw().StatusCode,
	}
}

func (c *Client) RawJsonCreateOrder(body []byte) RawOrderResponse {
	res := c.e.POST("/orders").WithHeader("Content-Type", "application/json").WithBytes(body).Expect()
	return RawOrderResponse{
		Body: res.JSON().Object().Raw(),
		Code: res.Raw().StatusCode,
	}
}

func (c *Client) GetOrder(id string) OrderResponse {
	res := c.e.GET("/orders/{id}").WithPath("id", id).Expect()

	res.Status(http.StatusOK)
	res.JSON().Object().Value("id").IsEqual(id)

	var resp OrderResponse
	res.JSON().Decode(&resp)

	return resp
}

func (c *Client) RawGetOrder(id string) RawOrderResponse {
	res := c.e.GET("/orders/{id}").WithPath("id", id).Expect()
	return RawOrderResponse{res.JSON().Object().Raw(), res.Raw().StatusCode}
}

func (c *Client) GetOrders() []any {
	res := c.e.GET("/orders").Expect()
	res.Status(http.StatusOK)
	return res.JSON().Array().Raw()
}

func (c *Client) DeleteOrder(id string, reason string) {
	res := c.e.DELETE("/orders/{id}").
		WithPath("id", id).
		WithQuery("reason", reason).
		Expect()
	res.Status(http.StatusNoContent)
}

func (c *Client) RawDeleteOrder(id string, reason string) RawOrderResponse {
	res := c.e.DELETE("/orders/{id}").
		WithPath("id", id).
		WithQuery("reason", reason).
		Expect()

	resp := RawOrderResponse{
		Code: res.Raw().StatusCode,
	}

	if resp.Code != http.StatusNoContent {
		resp.Body = res.JSON().Object().Raw()
	}

	return resp
}

func (c *Client) RemoveOrder(id, reason string) {
	c.e.DELETE("/orders/{id}/remove").
		WithPath("id", id).
		WithQuery("reason", reason).
		Expect().
		Status(http.StatusNoContent)
}

func (c *Client) RawRemoveOrder(id string, reason string) RawOrderResponse {
	res := c.e.DELETE("/orders/{id}/remove").
		WithPath("id", id).
		WithQuery("reason", reason).
		Expect()

	resp := RawOrderResponse{
		Code: res.Raw().StatusCode,
	}

	if resp.Code != http.StatusNoContent {
		resp.Body = res.JSON().Object().Raw()
	}

	return resp
}

func (c *Client) PatchOrder(id string, newStatus string) OrderResponse {
	res := c.e.PATCH("/orders/{id}/status").
		WithPath("id", id).
		WithJSON(ChangeStatusRequest{newStatus}).
		Expect()

	res.Status(http.StatusOK)
	res.JSON().Object().Value("id").IsEqual(id)

	var resp OrderResponse
	res.JSON().Decode(&resp)

	return resp
}

func (c *Client) RawPatchOrder(id string, newStatus string) RawOrderResponse {
	res := c.e.PATCH("/orders/{id}/status").
		WithPath("id", id).
		WithJSON(ChangeStatusRequest{newStatus}).
		Expect()

	return RawOrderResponse{res.JSON().Object().Raw(), res.Raw().StatusCode}
}
