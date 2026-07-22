package strategy

import (
	"errors"
	"time"
)

// SimpleQueue is the baseline strategy. It treats each chef as one slot
// that can work on one order at a time, and it completely ignores
// equipment. New orders go to whichever chef will be free soonest.
type SimpleQueue struct{}

func NewSimpleQueue() *SimpleQueue {
	return &SimpleQueue{}
}

func (s *SimpleQueue) Name() string {
	return "simple_queue"
}

func (s *SimpleQueue) Schedule(input ScheduleInput) (ScheduleResult, error) {
	if len(input.Chefs) == 0 {
		return ScheduleResult{}, errors.New("no chefs available right now")
	}

	// figure out when each chef becomes free, based on the orders
	// already sitting in the backlog. a chef with nothing assigned is free right now
	chefFreeAt := map[int64]int64{}
	for _, chef := range input.Chefs {
		chefFreeAt[chef.ID] = input.Now.Unix()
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

	// pick whichever chef is free soonest
	var bestChefID int64
	var bestFreeAt int64
	first := true
	for _, chef := range input.Chefs {
		freeAt := chefFreeAt[chef.ID]
		if first || freeAt < bestFreeAt {
			bestChefID = chef.ID
			bestFreeAt = freeAt
			first = false
		}
	}

	duration := dishDuration(input.NewOrderItems, input.DishByID)
	startAt := bestFreeAt
	if startAt < input.Now.Unix() {
		startAt = input.Now.Unix()
	}
	finishAt := startAt + int64(duration)

	chefID := bestChefID
	return ScheduleResult{
		EstimatedCompletionAt: time.Unix(finishAt, 0),
		AssignedChefID:        &chefID,
		QueuePosition:         len(input.OpenOrders) + 1,
	}, nil
}
