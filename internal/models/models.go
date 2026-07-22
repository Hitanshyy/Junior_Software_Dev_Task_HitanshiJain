package models

import "time"

//Each restaurant has its own chefs, equipment, dishes and orders....nothing is shared between restaurants.
type Restaurant struct {
	ID              int64
	Name            string
	DefaultStrategy string
	CreatedAt       time.Time
}

type Chef struct {
	ID           int64
	RestaurantID int64
	Name         string
	Status       string // "available" or "busy"
}

type Equipment struct {
	ID           int64
	RestaurantID int64
	Type         string
	Status       string // "available" or "busy"
}

type Dish struct {
	ID              int64
	RestaurantID    int64
	Name            string
	BasePrepSeconds int
}


type DishEquipment struct {
	DishID        int64
	EquipmentType string
}

type Order struct {
	ID                    int64
	RestaurantID          int64
	Status                string // received, preparing, ready, served, cancelled
	PlacedAt              time.Time
	EstimatedCompletionAt time.Time
	AssignedChefID        *int64 // nil if no chef assigned yet
	UpdatedAt             time.Time
}

type OrderItem struct {
	ID       int64
	OrderID  int64
	DishID   int64
	Quantity int
}


type ExecutionLog struct {
	ID                   int64
	OrderID              int64
	RestaurantID         int64
	CalculatedAt         time.Time
	EstimatedSeconds     int
	ElapsedSecondsAtCalc int
	OrderStatus          string
	AlgorithmUsed        string
	QueuePosition        int
	AssignedChefID       *int64
	Metadata             string // raw JSON string
}
