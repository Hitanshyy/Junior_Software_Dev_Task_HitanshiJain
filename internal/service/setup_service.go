package service

import (
	"errors"

	"moonwalk/internal/models"
	"moonwalk/internal/repository"
)

// SetupService handles the setup calls...adding restaurants, chefs, equipment and dishes. 
type SetupService struct {
	Restaurants *repository.RestaurantRepo
	Chefs       *repository.ChefRepo
	Equipment   *repository.EquipmentRepo
	Dishes      *repository.DishRepo
}

func NewSetupService(rr *repository.RestaurantRepo, cr *repository.ChefRepo, er *repository.EquipmentRepo, dr *repository.DishRepo) *SetupService {
	return &SetupService{Restaurants: rr, Chefs: cr, Equipment: er, Dishes: dr}
}

func (s *SetupService) CreateRestaurant(name string, strategy string) (*models.Restaurant, error) {
	if name == "" {
		return nil, errors.New("restaurant name is required")
	}
	return s.Restaurants.CreateRestaurant(name, strategy)
}

func (s *SetupService) AddChef(restaurantID int64, name string) (*models.Chef, error) {
	if name == "" {
		return nil, errors.New("chef name is required")
	}
	if _, err := s.Restaurants.GetRestaurant(s.Restaurants.DB, restaurantID); err != nil {
		return nil, errors.New("restaurant not found")
	}
	return s.Chefs.AddChef(restaurantID, name)
}

func (s *SetupService) AddEquipment(restaurantID int64, equipType string) (*models.Equipment, error) {
	if equipType == "" {
		return nil, errors.New("equipment type is required")
	}
	if _, err := s.Restaurants.GetRestaurant(s.Restaurants.DB, restaurantID); err != nil {
		return nil, errors.New("restaurant not found")
	}
	return s.Equipment.AddEquipment(restaurantID, equipType)
}

func (s *SetupService) AddDish(restaurantID int64, name string, basePrepSeconds int, neededEquipment []string) (*models.Dish, error) {
	if name == "" {
		return nil, errors.New("dish name is required")
	}
	if basePrepSeconds <= 0 {
		return nil, errors.New("base_prep_seconds must be greater than zero")
	}
	if _, err := s.Restaurants.GetRestaurant(s.Restaurants.DB, restaurantID); err != nil {
		return nil, errors.New("restaurant not found")
	}
	return s.Dishes.AddDish(restaurantID, name, basePrepSeconds, neededEquipment)
}
