package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"moonwalk/internal/service"
)

// Handler holds the services it needs to do its job. Handlers just read the request, call a service, write a
// response. All the real logic is in the service layer.
type Handler struct {
	Setup  *service.SetupService
	Orders *service.OrderService
}

func NewHandler(setup *service.SetupService, orders *service.OrderService) *Handler {
	return &Handler{Setup: setup, Orders: orders}
}


func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func pathID(r *http.Request, name string) (int64, bool) {
	raw := r.PathValue(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// restaurants

type createRestaurantRequest struct {
	Name            string `json:"name"`
	DefaultStrategy string `json:"default_strategy"`
}

func (h *Handler) CreateRestaurant(w http.ResponseWriter, r *http.Request) {
	var req createRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.DefaultStrategy == "" {
		req.DefaultStrategy = "simple_queue"
	}
	restaurant, err := h.Setup.CreateRestaurant(req.Name, req.DefaultStrategy)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, restaurant)
}

//chefs 

type addChefRequest struct {
	Name string `json:"name"`
}

func (h *Handler) AddChef(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}
	var req addChefRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	chef, err := h.Setup.AddChef(restaurantID, req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, chef)
}

//equipment

type addEquipmentRequest struct {
	Type string `json:"type"`
}

func (h *Handler) AddEquipment(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}
	var req addEquipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	equipment, err := h.Setup.AddEquipment(restaurantID, req.Type)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, equipment)
}

// dishes 

type addDishRequest struct {
	Name            string   `json:"name"`
	BasePrepSeconds int      `json:"base_prep_seconds"`
	NeededEquipment []string `json:"needed_equipment"`
}

func (h *Handler) AddDish(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}
	var req addDishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	dish, err := h.Setup.AddDish(restaurantID, req.Name, req.BasePrepSeconds, req.NeededEquipment)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, dish)
}

// orders 

type orderItemRequest struct {
	DishID   int64 `json:"dish_id"`
	Quantity int   `json:"quantity"`
}

type placeOrderRequest struct {
	Items []orderItemRequest `json:"items"`
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}
	var req placeOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	var items []service.NewOrderItem
	for _, it := range req.Items {
		items = append(items, service.NewOrderItem{DishID: it.DishID, Quantity: it.Quantity})
	}

	order, err := h.Orders.PlaceOrder(restaurantID, items)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (h *Handler) GetCountdown(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok1 := pathID(r, "id")
	orderID, ok2 := pathID(r, "orderId")
	if !ok1 || !ok2 {
		writeError(w, http.StatusBadRequest, "invalid id in URL")
		return
	}
	seconds, err := h.Orders.GetCountdown(restaurantID, orderID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"seconds_remaining": seconds})
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok1 := pathID(r, "id")
	orderID, ok2 := pathID(r, "orderId")
	if !ok1 || !ok2 {
		writeError(w, http.StatusBadRequest, "invalid id in URL")
		return
	}
	var req updateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	order, err := h.Orders.UpdateStatus(restaurantID, orderID, req.Status)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *Handler) GetOrderLogs(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok1 := pathID(r, "id")
	orderID, ok2 := pathID(r, "orderId")
	if !ok1 || !ok2 {
		writeError(w, http.StatusBadRequest, "invalid id in URL")
		return
	}
	logs, err := h.Orders.GetLogs(restaurantID, orderID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, logs)
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	restaurantID, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid restaurant id")
		return
	}
	orders, err := h.Orders.ListOrders(restaurantID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, orders)
}
