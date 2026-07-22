package strategy

import (
	"time"

	"moonwalk/internal/models"
)

// ScheduleInput is everything a strategy needs to figure out when a new
// order will be done. We pass all of it in as plain data so the strategy doesn't have to know about the database at all.
type ScheduleInput struct {
	Now time.Time

	Chefs     []models.Chef
	Equipment []models.Equipment

	// Orders already in the backlog (received or preparing), oldest first. The new order is NOT included in this list
	OpenOrders []models.Order

	// Items for each open order, keyed by order id.
	ItemsByOrder map[int64][]models.OrderItem

	// Dish info, keyed by dish id
	DishByID map[int64]models.Dish

	// Which equipment types each dish needs, keyed by dish id.
	EquipmentNeededByDish map[int64][]string

	NewOrderItems []models.OrderItem
}

type ScheduleResult struct {
	EstimatedCompletionAt time.Time
	AssignedChefID        *int64 // can be nil if we truly can't say yet
	QueuePosition         int
}

type Scheduler interface {
	Name() string
	Schedule(input ScheduleInput) (ScheduleResult, error)
}

// Registry just keeps a name -> Scheduler lookup table.
type Registry struct {
	strategies map[string]Scheduler
}

func NewRegistry() *Registry {
	reg := &Registry{strategies: map[string]Scheduler{}}
	reg.Register(NewSimpleQueue())
	reg.Register(NewResourceAware())
	return reg
}

func (r *Registry) Register(s Scheduler) {
	r.strategies[s.Name()] = s
}


func (r *Registry) Get(name string) Scheduler {
	if s, ok := r.strategies[name]; ok {
		return s
	}
	return r.strategies["simple_queue"]
}

func dishDuration(items []models.OrderItem, dishByID map[int64]models.Dish) int {
	total := 0
	for _, item := range items {
		dish, ok := dishByID[item.DishID]
		if !ok {
			continue // shouldn't happen, items are validated before we get here
		}
		total += dish.BasePrepSeconds * item.Quantity
	}
	return total
}


func neededEquipmentTypes(items []models.OrderItem, equipmentNeededByDish map[int64][]string) []string {
	seen := map[string]bool{}
	var types []string
	for _, item := range items {
		for _, t := range equipmentNeededByDish[item.DishID] {
			if !seen[t] {
				seen[t] = true
				types = append(types, t)
			}
		}
	}
	return types
}
