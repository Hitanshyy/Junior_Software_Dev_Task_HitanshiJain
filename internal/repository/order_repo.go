package repository

import (
	"database/sql"
	"time"

	"moonwalk/internal/models"
)

type OrderRepo struct {
	DB *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepo {
	return &OrderRepo{DB: db}
}

func (r *OrderRepo) CreateOrder(tx *sql.Tx, restaurantID int64, items []models.OrderItem, estimatedCompletionAt time.Time, assignedChefID *int64) (*models.Order, error) {
	now := time.Now()
	result, err := tx.Exec(
		`INSERT INTO orders (restaurant_id, status, placed_at, estimated_completion_at, assigned_chef_id, updated_at)
		 VALUES (?, 'received', ?, ?, ?, ?)`,
		restaurantID, now, estimatedCompletionAt, assignedChefID, now,
	)
	if err != nil {
		return nil, err
	}
	orderID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if _, err := tx.Exec(
			`INSERT INTO order_items (order_id, dish_id, quantity) VALUES (?, ?, ?)`,
			orderID, item.DishID, item.Quantity,
		); err != nil {
			return nil, err
		}
	}

	return &models.Order{
		ID:                    orderID,
		RestaurantID:          restaurantID,
		Status:                "received",
		PlacedAt:              now,
		EstimatedCompletionAt: estimatedCompletionAt,
		AssignedChefID:        assignedChefID,
		UpdatedAt:             now,
	}, nil
}

func (r *OrderRepo) GetOrder(restaurantID, orderID int64) (*models.Order, error) {
	row := r.DB.QueryRow(
		`SELECT id, restaurant_id, status, placed_at, estimated_completion_at, assigned_chef_id, updated_at
		 FROM orders WHERE id = ? AND restaurant_id = ?`,
		orderID, restaurantID,
	)
	return scanOrder(row)
}

func scanOrder(row *sql.Row) (*models.Order, error) {
	var o models.Order
	if err := row.Scan(&o.ID, &o.RestaurantID, &o.Status, &o.PlacedAt, &o.EstimatedCompletionAt, &o.AssignedChefID, &o.UpdatedAt); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) GetOrderItems(q Querier, orderID int64) ([]models.OrderItem, error) {
	rows, err := q.Query(`SELECT id, order_id, dish_id, quantity FROM order_items WHERE order_id = ?`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.DishID, &it.Quantity); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

// GetOpenOrders returns every order for a restaurant that is still in the backlog (not finished, not cancelled), oldest first. 
func (r *OrderRepo) GetOpenOrders(q Querier, restaurantID int64) ([]models.Order, error) {
	rows, err := q.Query(
		`SELECT id, restaurant_id, status, placed_at, estimated_completion_at, assigned_chef_id, updated_at
		 FROM orders WHERE restaurant_id = ? AND status IN ('received', 'preparing')
		 ORDER BY placed_at ASC`,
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

// UpdateOrderStatus moves an order to a new status.
func (r *OrderRepo) UpdateOrderStatus(tx *sql.Tx, orderID int64, status string) error {
	_, err := tx.Exec(`UPDATE orders SET status = ?, updated_at = ? WHERE id = ?`, status, time.Now(), orderID)
	return err
}

// UpdateOrderSchedule saves a freshly calculated ETA and chef assignment
// for an order 
func (r *OrderRepo) UpdateOrderSchedule(tx *sql.Tx, orderID int64, estimatedCompletionAt time.Time, assignedChefID *int64) error {
	_, err := tx.Exec(
		`UPDATE orders SET estimated_completion_at = ?, assigned_chef_id = ?, updated_at = ? WHERE id = ?`,
		estimatedCompletionAt, assignedChefID, time.Now(), orderID,
	)
	return err
}
