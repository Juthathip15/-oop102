package http

import (
	"encoding/json"
	"net/http"

	"coffee-shop/usecase"
)

// CoffeeHandler handles HTTP requests for coffee-related operations.
type CoffeeHandler struct {
	orderUC *usecase.OrderUseCase
}

// NewCoffeeHandler creates a new CoffeeHandler.
func NewCoffeeHandler(orderUC *usecase.OrderUseCase) *CoffeeHandler {
	return &CoffeeHandler{
		orderUC: orderUC,
	}
}

// GetCoffees handles GET /coffees.
func (h *CoffeeHandler) GetCoffees(w http.ResponseWriter, r *http.Request) {
	coffees, err := h.orderUC.GetMenu()
	if err != nil {
		http.Error(w, "Failed to fetch coffees", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(coffees)
}