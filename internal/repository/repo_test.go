package repository

import (
	"database/sql"
	"testing"
	"time"

	"moonwalk/internal/models"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := OpenDB()
	if err != nil {
		t.Fatalf("could not open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateOrderAndGetItems(t *testing.T) {
	db := newTestDB(t)
	restaurants := NewRestaurantRepo(db)
	dishes := NewDishRepo(db)
	orders := NewOrderRepo(db)

	restaurant, _ := restaurants.CreateRestaurant("MoonWalk", "simple_queue")
	dish, _ := dishes.AddDish(restaurant.ID, "Comet Pizza", 30, nil)

	tx, _ := db.Begin()
	items := []models.OrderItem{{DishID: dish.ID, Quantity: 2}}
	order, err := orders.CreateOrder(tx, restaurant.ID, items, time.Now().Add(30*time.Second), nil)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	tx.Commit()

	if order.Status != "received" {
		t.Errorf("got status %q, want %q", order.Status, "received")
	}

	savedItems, err := orders.GetOrderItems(db, order.ID)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if len(savedItems) != 1 || savedItems[0].Quantity != 2 {
		t.Errorf("got %v, want one item with quantity 2", savedItems)
	}
}

// GetOpenOrders is what the scheduler leans on to know what's still in
// the backlog, so it's worth checking it actually drops finished orders.
func TestGetOpenOrdersOnlyReturnsUnfinishedOnes(t *testing.T) {
	db := newTestDB(t)
	restaurants := NewRestaurantRepo(db)
	dishes := NewDishRepo(db)
	orders := NewOrderRepo(db)

	restaurant, _ := restaurants.CreateRestaurant("MoonWalk", "simple_queue")
	dish, _ := dishes.AddDish(restaurant.ID, "Comet Pizza", 30, nil)
	items := []models.OrderItem{{DishID: dish.ID, Quantity: 1}}

	tx, _ := db.Begin()
	orderA, _ := orders.CreateOrder(tx, restaurant.ID, items, time.Now(), nil)
	orderB, _ := orders.CreateOrder(tx, restaurant.ID, items, time.Now(), nil)
	tx.Commit()

	// finish orderA, leave orderB open
	tx, _ = db.Begin()
	orders.UpdateOrderStatus(tx, orderA.ID, "preparing")
	orders.UpdateOrderStatus(tx, orderA.ID, "ready")
	tx.Commit()

	open, err := orders.GetOpenOrders(db, restaurant.ID)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if len(open) != 1 || open[0].ID != orderB.ID {
		t.Errorf("got %v, want only order %d left open", open, orderB.ID)
	}
}
