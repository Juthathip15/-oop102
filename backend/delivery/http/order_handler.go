package http

import (
	"encoding/json"
	"net/http"

	"coffee-shop/usecase"
)

// OrderRequestDTO represents the incoming JSON payload for creating an order.
type OrderRequestDTO struct {
	Items []struct {
		CoffeeID string `json:"coffee_id"`
		Quantity int    `json:"quantity"`
	} `json:"items"`
}

// OrderResponseDTO represents the outgoing JSON response for an order.
type OrderResponseDTO struct {
	OrderID string `json:"order_id"`
	Total   float64 `json:"total"`
	Status  string `json:"status"`
}

// SummaryResponseDTO represents the outgoing JSON response for the summary.
type SummaryResponseDTO struct {
	TotalOrders int     `json:"total_orders"`
	TotalRevenue float64 `json:"total_revenue"`
}

// OrderHandler handles HTTP requests for order-related operations.
type OrderHandler struct {
	orderUC *usecase.OrderUseCase
}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler(orderUC *usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{
		orderUC: orderUC,
	}
}

// CreateOrder handles POST /orders.
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var reqDTO OrderRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&reqDTO); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Map DTO to usecase request
	orderReq := usecase.OrderRequest{
		Items: make([]usecase.OrderItemRequest, len(reqDTO.Items)),
	}
	for i, item := range reqDTO.Items {
		orderReq.Items[i] = usecase.OrderItemRequest{
			CoffeeID: item.CoffeeID,
			Quantity: item.Quantity,
		}
	}

	// Call usecase
	order, err := h.orderUC.PlaceOrder(orderReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map usecase response to DTO
	respDTO := OrderResponseDTO{
		OrderID: order.ID,
		Total:   order.Total,
		Status:  order.Status,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respDTO)
}

// GetOrders handles GET /orders.
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderUC.GetAllOrders()
	if err != nil {
		http.Error(w, "Failed to fetch orders", http.StatusInternalServerError)
		return
	}

	// Map usecase response to DTO
	respDTOs := make([]OrderResponseDTO, len(orders))
	for i, order := range orders {
		items := make([]struct {
			CoffeeName string  `json:"coffee_name"`
			Quantity   int     `json:"quantity"`
			Price      float64 `json:"price"`
		}, len(order.Items))
		for j, item := range order.Items {
			items[j] = struct {
				CoffeeName string  `json:"coffee_name"`
				Quantity   int     `json:"quantity"`
				Price      float64 `json:"price"`
			}{
				CoffeeName: item.Coffee.Name,
				Quantity:   item.Quantity,
				Price:      item.Coffee.Price,
			}
		}
		respDTOs[i] = OrderResponseDTO{
			OrderID: order.ID,
			Items:   items,
			Total:   order.Total,
			Status:  order.Status,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respDTOs)
}

// GetSummary handles GET /summary.
func (h *OrderHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.orderUC.GetSummary()
	if err != nil {
		http.Error(w, "Failed to fetch summary", http.StatusInternalServerError)
		return
	}

	// Map usecase response to DTO
	respDTO := SummaryResponseDTO{
		TotalOrders: summary.TotalOrders,
		TotalRevenue: summary.TotalRevenue,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respDTO)
}