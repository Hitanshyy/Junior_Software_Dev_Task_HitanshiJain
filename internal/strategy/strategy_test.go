package strategy

import (
	"testing"
	"time"

	"moonwalk/internal/models"
)

func TestSimpleQueuePicksAFreeChef(t *testing.T) {
	now := time.Now()
	dishID := int64(1)

	input := ScheduleInput{
		Now:           now,
		Chefs:         []models.Chef{{ID: 1, Status: "available"}, {ID: 2, Status: "available"}},
		DishByID:      map[int64]models.Dish{dishID: {ID: dishID, BasePrepSeconds: 60}},
		NewOrderItems: []models.OrderItem{{DishID: dishID, Quantity: 1}},
	}

	result, err := NewSimpleQueue().Schedule(input)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if result.AssignedChefID == nil {
		t.Fatal("expected a chef to be assigned")
	}
	gotSeconds := int(result.EstimatedCompletionAt.Sub(now).Seconds())
	if gotSeconds < 59 || gotSeconds > 60 {
		t.Errorf("got %d seconds until done, want 60", gotSeconds)
	}
}

func TestSimpleQueueSendsNewOrderToLeastBusyChef(t *testing.T) {
	now := time.Now()
	dishID := int64(1)
	busyChefID := int64(1)

	input := ScheduleInput{
		Now:   now,
		Chefs: []models.Chef{{ID: 1, Status: "busy"}, {ID: 2, Status: "available"}},
		OpenOrders: []models.Order{
			{ID: 100, AssignedChefID: &busyChefID, EstimatedCompletionAt: now.Add(5 * time.Minute)},
		},
		DishByID:      map[int64]models.Dish{dishID: {ID: dishID, BasePrepSeconds: 60}},
		NewOrderItems: []models.OrderItem{{DishID: dishID, Quantity: 1}},
	}

	result, err := NewSimpleQueue().Schedule(input)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	if *result.AssignedChefID != 2 {
		t.Errorf("got chef %d, want chef 2 (the free one)", *result.AssignedChefID)
	}
}

func TestSimpleQueueFailsWithNoChefs(t *testing.T) {
	input := ScheduleInput{
		Now:           time.Now(),
		NewOrderItems: []models.OrderItem{{DishID: 1, Quantity: 1}},
	}

	_, err := NewSimpleQueue().Schedule(input)
	if err == nil {
		t.Fatal("expected an error when there are no chefs")
	}
}

func TestResourceAwareStartsRightAwayWhenEverythingIsFree(t *testing.T) {
	now := time.Now()
	dishID := int64(1)

	input := ScheduleInput{
		Now:                   now,
		Chefs:                 []models.Chef{{ID: 1, Status: "available"}},
		Equipment:             []models.Equipment{{ID: 1, Type: "oven"}},
		DishByID:              map[int64]models.Dish{dishID: {ID: dishID, BasePrepSeconds: 30}},
		EquipmentNeededByDish: map[int64][]string{dishID: {"oven"}},
		NewOrderItems:         []models.OrderItem{{DishID: dishID, Quantity: 1}},
	}

	result, err := NewResourceAware().Schedule(input)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	gotSeconds := int(result.EstimatedCompletionAt.Sub(now).Seconds())
	if gotSeconds < 29 || gotSeconds > 30 {
		t.Errorf("got %d seconds until done, want 30", gotSeconds)
	}
}

//  When two chefs are free, but there's only one oven, so the second order has to wait for the oven even
// though it could grab a chef right away.
func TestResourceAwareQueuesBehindABusyOven(t *testing.T) {
	now := time.Now()
	dishID := int64(1)

	input := ScheduleInput{
		Now:       now,
		Chefs:     []models.Chef{{ID: 1, Status: "available"}, {ID: 2, Status: "available"}},
		Equipment: []models.Equipment{{ID: 1, Type: "oven"}},
		OpenOrders: []models.Order{
			{ID: 100, EstimatedCompletionAt: now.Add(30 * time.Second)},
		},
		ItemsByOrder: map[int64][]models.OrderItem{
			100: {{DishID: dishID, Quantity: 1}},
		},
		DishByID:              map[int64]models.Dish{dishID: {ID: dishID, BasePrepSeconds: 30}},
		EquipmentNeededByDish: map[int64][]string{dishID: {"oven"}},
		NewOrderItems:         []models.OrderItem{{DishID: dishID, Quantity: 1}},
	}

	result, err := NewResourceAware().Schedule(input)
	if err != nil {
		t.Fatalf("did not expect an error, got %v", err)
	}
	gotSeconds := int(result.EstimatedCompletionAt.Sub(now).Seconds())
	if gotSeconds < 59 || gotSeconds > 60 {
		t.Errorf("got %d seconds until done, want around 60 (waiting for the oven)", gotSeconds)
	}
}

func TestResourceAwareFailsWhenNeededEquipmentDoesNotExist(t *testing.T) {
	dishID := int64(1)

	input := ScheduleInput{
		Now:                   time.Now(),
		Chefs:                 []models.Chef{{ID: 1, Status: "available"}},
		DishByID:              map[int64]models.Dish{dishID: {ID: dishID, BasePrepSeconds: 15}},
		EquipmentNeededByDish: map[int64][]string{dishID: {"oven"}},
		NewOrderItems:         []models.OrderItem{{DishID: dishID, Quantity: 1}},
	}

	_, err := NewResourceAware().Schedule(input)
	if err == nil {
		t.Fatal("expected an error since the restaurant has no oven configured")
	}
}
