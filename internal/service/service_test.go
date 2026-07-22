package service

import (
	"testing"

	"moonwalk/internal/repository"
	"moonwalk/internal/strategy"
)

type testSetup struct {
	orders *OrderService
	setup  *SetupService
}

func newTestSetup(t *testing.T) *testSetup {
	t.Helper()
	db, err := repository.OpenDB()
	if err != nil {
		t.Fatalf("could not open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	restaurantRepo := repository.NewRestaurantRepo(db)
	chefRepo := repository.NewChefRepo(db)
	equipmentRepo := repository.NewEquipmentRepo(db)
	dishRepo := repository.NewDishRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	logRepo := repository.NewLogRepo(db)
	registry := strategy.NewRegistry()

	return &testSetup{
		orders: NewOrderService(db, restaurantRepo, chefRepo, equipmentRepo, dishRepo, orderRepo, logRepo, registry),
		setup:  NewSetupService(restaurantRepo, chefRepo, equipmentRepo, dishRepo),
	}
}

func TestCreateRestaurantRequiresAName(t *testing.T) {
	ts := newTestSetup(t)

	_, err := ts.setup.CreateRestaurant("", "simple_queue")
	if err == nil {
		t.Fatal("expected an error when the name is blank")
	}
}

func TestAddDishRequiresPositivePrepTime(t *testing.T) {
	ts := newTestSetup(t)
	restaurant, _ := ts.setup.CreateRestaurant("MoonWalk", "simple_queue")

	_, err := ts.setup.AddDish(restaurant.ID, "Comet Pizza", 0, nil)
	if err == nil {
		t.Fatal("expected an error when prep time is zero")
	}
}

func TestPlaceOrderRejectsEmptyItems(t *testing.T) {
	ts := newTestSetup(t)
	restaurant, _ := ts.setup.CreateRestaurant("MoonWalk", "simple_queue")
	ts.setup.AddChef(restaurant.ID, "Chef Nova")

	_, err := ts.orders.PlaceOrder(restaurant.ID, nil)
	if err == nil {
		t.Fatal("expected an error when the order has no items")
	}
}

func TestPlaceOrderRejectsUnknownDish(t *testing.T) {
	ts := newTestSetup(t)
	restaurant, _ := ts.setup.CreateRestaurant("MoonWalk", "simple_queue")
	ts.setup.AddChef(restaurant.ID, "Chef Nova")

	_, err := ts.orders.PlaceOrder(restaurant.ID, []NewOrderItem{{DishID: 999, Quantity: 1}})
	if err == nil {
		t.Fatal("expected an error for a dish that doesn't exist")
	}
}

func TestUpdateStatusRejectsSkippingAhead(t *testing.T) {
	ts := newTestSetup(t)
	restaurant, _ := ts.setup.CreateRestaurant("MoonWalk", "simple_queue")
	ts.setup.AddChef(restaurant.ID, "Chef Nova")
	dish, _ := ts.setup.AddDish(restaurant.ID, "Comet Pizza", 30, nil)
	order, _ := ts.orders.PlaceOrder(restaurant.ID, []NewOrderItem{{DishID: dish.ID, Quantity: 1}})

	// received can't jump straight to "served", it has to go through
	// preparing and ready first
	_, err := ts.orders.UpdateStatus(restaurant.ID, order.ID, "served")
	if err == nil {
		t.Fatal("expected an error when skipping ahead in the status flow")
	}
}

func TestFinishingAnOrderReschedulesTheOneBehindIt(t *testing.T) {
	ts := newTestSetup(t)
	restaurant, _ := ts.setup.CreateRestaurant("MoonWalk", "resource_aware")
	ts.setup.AddChef(restaurant.ID, "Chef Nova")
	ts.setup.AddChef(restaurant.ID, "Chef Orion")
	ts.setup.AddEquipment(restaurant.ID, "oven")
	dish, _ := ts.setup.AddDish(restaurant.ID, "Comet Pizza", 30, []string{"oven"})

	orderOne, err := ts.orders.PlaceOrder(restaurant.ID, []NewOrderItem{{DishID: dish.ID, Quantity: 1}})
	if err != nil {
		t.Fatalf("did not expect an error placing order one, got %v", err)
	}
	orderTwo, err := ts.orders.PlaceOrder(restaurant.ID, []NewOrderItem{{DishID: dish.ID, Quantity: 1}})
	if err != nil {
		t.Fatalf("did not expect an error placing order two, got %v", err)
	}

	countdownBefore, _ := ts.orders.GetCountdown(restaurant.ID, orderTwo.ID)
	if countdownBefore < 45 {
		t.Fatalf("expected order two to be queued behind the oven, got a %ds countdown", countdownBefore)
	}

	if _, err := ts.orders.UpdateStatus(restaurant.ID, orderOne.ID, "preparing"); err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if _, err := ts.orders.UpdateStatus(restaurant.ID, orderOne.ID, "ready"); err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}

	countdownAfter, _ := ts.orders.GetCountdown(restaurant.ID, orderTwo.ID)
	if countdownAfter >= countdownBefore {
		t.Errorf("expected order two's countdown to drop after the oven freed up, got %ds before and %ds after", countdownBefore, countdownAfter)
	}
	if countdownAfter > 35 {
		t.Errorf("expected order two to start soon after the oven freed up, got a %ds countdown", countdownAfter)
	}

	logs, err := ts.orders.GetLogs(restaurant.ID, orderTwo.ID)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if len(logs) < 2 {
		t.Errorf("expected at least 2 log entries for order two (placed + rescheduled), got %d", len(logs))
	}
}
