package main

import (
	"log"
	"net/http"

	"moonwalk/internal/handler"
	"moonwalk/internal/repository"
	"moonwalk/internal/service"
	"moonwalk/internal/strategy"
)

func main() {
	db, err := repository.OpenDB()
	if err != nil {
		log.Fatalf("could not open database: %v", err)
	}
	defer db.Close()

	// repositories - one per table, plain SQL underneath
	restaurantRepo := repository.NewRestaurantRepo(db)
	chefRepo := repository.NewChefRepo(db)
	equipmentRepo := repository.NewEquipmentRepo(db)
	dishRepo := repository.NewDishRepo(db)
	orderRepo := repository.NewOrderRepo(db)
	logRepo := repository.NewLogRepo(db)

	// the two scheduling strategies, picked by name at request time
	strategies := strategy.NewRegistry()

	// services - the actual business logic
	setupService := service.NewSetupService(restaurantRepo, chefRepo, equipmentRepo, dishRepo)
	orderService := service.NewOrderService(db, restaurantRepo, chefRepo, equipmentRepo, dishRepo, orderRepo, logRepo, strategies)

	// handlers + routes
	h := handler.NewHandler(setupService, orderService)
	router := handler.NewRouter(h)

	addr := ":8080"
	log.Printf("MoonWalk kitchen server listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
