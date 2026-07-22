package strategy

import (
	"errors"
	"fmt"
	"time"
)

// ResourceAware is the more accurate strategy. An order can only start
// once it has BOTH a free chef and every piece of equipment its dishes need. 
type ResourceAware struct{}

func NewResourceAware() *ResourceAware {
	return &ResourceAware{}
}

func (r *ResourceAware) Name() string {
	return "resource_aware"
}

func (r *ResourceAware) Schedule(input ScheduleInput) (ScheduleResult, error) {
	if len(input.Chefs) == 0 {
		return ScheduleResult{}, errors.New("no chefs available right now")
	}

	now := input.Now.Unix()

	chefFreeAt := map[int64]int64{}
	for _, chef := range input.Chefs {
		chefFreeAt[chef.ID] = now
	}
	for _, order := range input.OpenOrders {
		if order.AssignedChefID == nil {
			continue
		}
		finishTime := order.EstimatedCompletionAt.Unix()
		if finishTime > chefFreeAt[*order.AssignedChefID] {
			chefFreeAt[*order.AssignedChefID] = finishTime
		}
	}
	typeSlots := map[string][]int64{}
	for _, e := range input.Equipment {
		typeSlots[e.Type] = append(typeSlots[e.Type], now)
	}


	for _, order := range input.OpenOrders {
		items := input.ItemsByOrder[order.ID]
		neededTypes := neededEquipmentTypes(items, input.EquipmentNeededByDish)
		for _, t := range neededTypes {
			slots := typeSlots[t]
			if len(slots) == 0 {
				continue 
			}
			idx := earliestFreeSlot(slots)
			finishAt := order.EstimatedCompletionAt.Unix()
			if finishAt > slots[idx] {
				slots[idx] = finishAt
			}
		}
	}

	duration := dishDuration(input.NewOrderItems, input.DishByID)
	neededTypes := neededEquipmentTypes(input.NewOrderItems, input.EquipmentNeededByDish)

	for _, t := range neededTypes {
		if len(typeSlots[t]) == 0 {
			return ScheduleResult{}, fmt.Errorf("restaurant has no %q equipment configured", t)
		}
	}

	var bestChefID int64
	var chefReadyAt int64
	first := true
	for _, chef := range input.Chefs {
		freeAt := chefFreeAt[chef.ID]
		if first || freeAt < chefReadyAt {
			bestChefID = chef.ID
			chefReadyAt = freeAt
			first = false
		}
	}

	equipmentReadyAt := now
	for _, t := range neededTypes {
		idx := earliestFreeSlot(typeSlots[t])
		if typeSlots[t][idx] > equipmentReadyAt {
			equipmentReadyAt = typeSlots[t][idx]
		}
	}

	// the order can only start once BOTH chef and equipment are ready
	startAt := chefReadyAt
	if equipmentReadyAt > startAt {
		startAt = equipmentReadyAt
	}
	if startAt < now {
		startAt = now
	}
	finishAt := startAt + int64(duration)

	chefID := bestChefID
	return ScheduleResult{
		EstimatedCompletionAt: time.Unix(finishAt, 0),
		AssignedChefID:        &chefID,
		QueuePosition:         len(input.OpenOrders) + 1,
	}, nil
}

func earliestFreeSlot(slots []int64) int {
	best := 0
	for i, v := range slots {
		if v < slots[best] {
			best = i
		}
	}
	return best
}
