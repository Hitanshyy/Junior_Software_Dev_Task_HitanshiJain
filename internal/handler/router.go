package handler

import "net/http"

// NewRouter wires every URL to the handler that should answer it.
// Nothing fancy - just Go's built-in mux.
func NewRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /restaurants", h.CreateRestaurant)
	mux.HandleFunc("POST /restaurants/{id}/chefs", h.AddChef)
	mux.HandleFunc("POST /restaurants/{id}/equipment", h.AddEquipment)
	mux.HandleFunc("POST /restaurants/{id}/dishes", h.AddDish)
	mux.HandleFunc("POST /restaurants/{id}/orders", h.PlaceOrder)
	mux.HandleFunc("GET /restaurants/{id}/orders", h.ListOrders)
	mux.HandleFunc("GET /restaurants/{id}/orders/{orderId}/countdown", h.GetCountdown)
	mux.HandleFunc("PATCH /restaurants/{id}/orders/{orderId}/status", h.UpdateOrderStatus)
	mux.HandleFunc("GET /restaurants/{id}/orders/{orderId}/logs", h.GetOrderLogs)

	return mux
}
