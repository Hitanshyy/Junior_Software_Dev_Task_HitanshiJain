package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"moonwalk/internal/models"
	"moonwalk/internal/repository"
	"moonwalk/internal/strategy"
)

// NewOrderItem is what a caller sends us when placing an order - just a
// dish id and how many of it they want.
type NewOrderItem struct {
	DishID   int64
	Quantity int
}

type OrderService struct {
	DB          *sql.DB
	Restaurants *repository.RestaurantRepo
	Chefs       *repository.ChefRepo
	Equipment   *repository.EquipmentRepo
	Dishes      *repository.DishRepo
	Orders      *repository.OrderRepo
	Logs        *repository.LogRepo
	Strategies  *strategy.Registry
}

func NewOrderService(db *sql.DB, rr *repository.RestaurantRepo, cr *repository.ChefRepo, er *repository.EquipmentRepo, dr *repository.DishRepo, or *repository.OrderRepo, lr *repository.LogRepo, reg *strategy.Registry) *OrderService {
	return &OrderService{
		DB: db, Restaurants: rr, Chefs: cr, Equipment: er, Dishes: dr, Orders: or, Logs: lr, Strategies: reg,
	}
}

// PlaceOrder validates the request, runs the restaurant's scheduling
// strategy, and saves the new order along with its first execution log.
func (s *OrderService) PlaceOrder(restaurantID int64, itemsIn []NewOrderItem) (*models.Order, error) {
	restaurant, err := s.Restaurants.GetRestaurant(s.DB, restaurantID)
	if err != nil {
		return nil, errors.New("restaurant not found")
	}

	if len(itemsIn) == 0 {
		return nil, errors.New("an order needs at least one item")
	}

	var newItems []models.OrderItem
	for _, in := range itemsIn {
		if in.Quantity <= 0 {
			return nil, errors.New("item quantity must be greater than zero")
		}
		if _, err := s.Dishes.GetDish(s.DB, restaurantID, in.DishID); err != nil {
			return nil, errors.New("unknown dish in order")
		}
		newItems = append(newItems, models.OrderItem{DishID: in.DishID, Quantity: in.Quantity})
	}

	openOrders, err := s.Orders.GetOpenOrders(s.DB, restaurantID)
	if err != nil {
		return nil, err
	}

	input, err := s.buildScheduleInput(s.DB, restaurantID, openOrders, newItems)
	if err != nil {
		return nil, err
	}

	scheduler := s.Strategies.Get(restaurant.DefaultStrategy)
	result, err := scheduler.Schedule(input)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	order, err := s.Orders.CreateOrder(tx, restaurantID, newItems, result.EstimatedCompletionAt, result.AssignedChefID)
	if err != nil {
		return nil, err
	}

	if err := s.writeLog(tx, order.ID, restaurantID, "received", 0, scheduler.Name(), result); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return order, nil
}


func (s *OrderService) GetCountdown(restaurantID, orderID int64) (int, error) {
	order, err := s.Orders.GetOrder(restaurantID, orderID)
	if err != nil {
		return 0, errors.New("order not found")
	}
	remaining := int(time.Until(order.EstimatedCompletionAt).Seconds())
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

// validNextStatus says which statuses an order is allowed to move to
// from its current status.
var validNextStatus = map[string][]string{
	"received":  {"preparing", "cancelled"},
	"preparing": {"ready", "cancelled"},
	"ready":     {"served"},
}

func isValidTransition(from, to string) bool {
	for _, allowed := range validNextStatus[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// statusFreesResources tells whether moving to this status means chef and any equipment the order was using become available again.
func statusFreesResources(status string) bool {
	return status == "ready" || status == "served" || status == "cancelled"
}

// UpdateStatus moves an order to a new status and, if that frees up a chef or equipment, reschedules everything still queued behind it.
func (s *OrderService) UpdateStatus(restaurantID, orderID int64, newStatus string) (*models.Order, error) {
	order, err := s.Orders.GetOrder(restaurantID, orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if !isValidTransition(order.Status, newStatus) {
		return nil, errors.New("cannot move order from " + order.Status + " to " + newStatus)
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := s.Orders.UpdateOrderStatus(tx, orderID, newStatus); err != nil {
		return nil, err
	}

	if order.AssignedChefID != nil {
		if newStatus == "preparing" {
			if err := s.Chefs.SetChefStatus(tx, *order.AssignedChefID, "busy"); err != nil {
				return nil, err
			}
		}
		if statusFreesResources(newStatus) {
			if err := s.Chefs.SetChefStatus(tx, *order.AssignedChefID, "available"); err != nil {
				return nil, err
			}
		}
	}

	if statusFreesResources(newStatus) {
		if err := s.rescheduleQueue(tx, restaurantID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.Orders.GetOrder(restaurantID, orderID)
}

// rescheduleQueue re-runs the scheduling strategy for every order still waiting in the backlog, oldest first, so each one gets an ETA that
// reflects the resource that just freed up.
func (s *OrderService) rescheduleQueue(tx *sql.Tx, restaurantID int64) error {
	restaurant, err := s.Restaurants.GetRestaurant(tx, restaurantID)
	if err != nil {
		return err
	}
	scheduler := s.Strategies.Get(restaurant.DefaultStrategy)

	remaining, err := s.Orders.GetOpenOrders(tx, restaurantID)
	if err != nil {
		return err
	}

	// committed holds the orders we've already recalculated in this pass, so each next order sees the ones ahead of it with their fresh ETAs
	var committed []models.Order

	for _, order := range remaining {
		items, err := s.Orders.GetOrderItems(tx, order.ID)
		if err != nil {
			return err
		}

		input, err := s.buildScheduleInput(tx, restaurantID, committed, items)
		if err != nil {
			return err
		}

		result, err := scheduler.Schedule(input)
		if err != nil {
			return err
		}

		if err := s.Orders.UpdateOrderSchedule(tx, order.ID, result.EstimatedCompletionAt, result.AssignedChefID); err != nil {
			return err
		}

		elapsed := int(time.Since(order.PlacedAt).Seconds())
		if err := s.writeLog(tx, order.ID, restaurantID, order.Status, elapsed, scheduler.Name(), result); err != nil {
			return err
		}

		order.EstimatedCompletionAt = result.EstimatedCompletionAt
		order.AssignedChefID = result.AssignedChefID
		committed = append(committed, order)
	}

	return nil
}

// buildScheduleInput gathers everything a strategy needs...chefs, equipment, the current backlog and its items, and dish info.
func (s *OrderService) buildScheduleInput(q repository.Querier, restaurantID int64, openOrders []models.Order, newItems []models.OrderItem) (strategy.ScheduleInput, error) {
	chefs, err := s.Chefs.GetChefs(q, restaurantID)
	if err != nil {
		return strategy.ScheduleInput{}, err
	}
	equipment, err := s.Equipment.GetEquipment(q, restaurantID)
	if err != nil {
		return strategy.ScheduleInput{}, err
	}

	itemsByOrder := map[int64][]models.OrderItem{}
	dishByID := map[int64]models.Dish{}
	equipmentNeededByDish := map[int64][]string{}

	loadDish := func(dishID int64) error {
		if _, ok := dishByID[dishID]; ok {
			return nil
		}
		dish, err := s.Dishes.GetDish(q, restaurantID, dishID)
		if err != nil {
			return err
		}
		dishByID[dishID] = *dish
		needed, err := s.Dishes.GetNeededEquipment(q, dishID)
		if err != nil {
			return err
		}
		equipmentNeededByDish[dishID] = needed
		return nil
	}

	for _, order := range openOrders {
		items, err := s.Orders.GetOrderItems(q, order.ID)
		if err != nil {
			return strategy.ScheduleInput{}, err
		}
		itemsByOrder[order.ID] = items
		for _, item := range items {
			if err := loadDish(item.DishID); err != nil {
				return strategy.ScheduleInput{}, err
			}
		}
	}

	for _, item := range newItems {
		if err := loadDish(item.DishID); err != nil {
			return strategy.ScheduleInput{}, err
		}
	}

	return strategy.ScheduleInput{
		Now:                   time.Now(),
		Chefs:                 chefs,
		Equipment:             equipment,
		OpenOrders:            openOrders,
		ItemsByOrder:          itemsByOrder,
		DishByID:              dishByID,
		EquipmentNeededByDish: equipmentNeededByDish,
		NewOrderItems:         newItems,
	}, nil
}

func (s *OrderService) writeLog(tx *sql.Tx, orderID, restaurantID int64, orderStatus string, elapsedSeconds int, algorithm string, result strategy.ScheduleResult) error {
	meta, _ := json.Marshal(map[string]any{
		"queue_position": result.QueuePosition,
	})

	estimatedSeconds := int(time.Until(result.EstimatedCompletionAt).Seconds())
	if estimatedSeconds < 0 {
		estimatedSeconds = 0
	}

	return s.Logs.WriteLog(tx, models.ExecutionLog{
		OrderID:              orderID,
		RestaurantID:         restaurantID,
		EstimatedSeconds:     estimatedSeconds,
		ElapsedSecondsAtCalc: elapsedSeconds,
		OrderStatus:          orderStatus,
		AlgorithmUsed:        algorithm,
		QueuePosition:        result.QueuePosition,
		AssignedChefID:       result.AssignedChefID,
		Metadata:             string(meta),
	})
}

// GetLogs returns the execution history for one order
func (s *OrderService) GetLogs(restaurantID, orderID int64) ([]models.ExecutionLog, error) {
	if _, err := s.Orders.GetOrder(restaurantID, orderID); err != nil {
		return nil, errors.New("order not found")
	}
	return s.Logs.GetLogs(orderID)
}

// ListOrders returns every order for a restaurant
func (s *OrderService) ListOrders(restaurantID int64) ([]models.Order, error) {
	if _, err := s.Restaurants.GetRestaurant(s.DB, restaurantID); err != nil {
		return nil, errors.New("restaurant not found")
	}
	rows, err := s.DB.Query(
		`SELECT id, restaurant_id, status, placed_at, estimated_completion_at, assigned_chef_id, updated_at
		 FROM orders WHERE restaurant_id = ? ORDER BY placed_at ASC`,
		restaurantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.RestaurantID, &o.Status, &o.PlacedAt, &o.EstimatedCompletionAt, &o.AssignedChefID, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}
