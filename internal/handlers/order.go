package handlers

const (
	cooking string = "cooking"
)

type CreateOrderRequest struct {
	Order []string `json:"order"`
}

type GetOrdersRequest struct {
	ID int `json:"id"`
}

type GetOrdersResponse struct {
	Status string   `json:"status"`
	Dishes []string `json:"dishes"`
}
