package repository

import (
	"database/sql"

	"moonwalk/internal/models"
)

type DishRepo struct {
	DB *sql.DB
}

func NewDishRepo(db *sql.DB) *DishRepo {
	return &DishRepo{DB: db}
}

// AddDish creates a dish and, if given, saves which equipment types it needs.
func (r *DishRepo) AddDish(restaurantID int64, name string, basePrepSeconds int, neededEquipment []string) (*models.Dish, error) {
	result, err := r.DB.Exec(
		`INSERT INTO dishes (restaurant_id, name, base_prep_seconds) VALUES (?, ?, ?)`,
		restaurantID, name, basePrepSeconds,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	for _, equipType := range neededEquipment {
		if _, err := r.DB.Exec(
			`INSERT INTO dish_equipment (dish_id, equipment_type) VALUES (?, ?)`,
			id, equipType,
		); err != nil {
			return nil, err
		}
	}

	return &models.Dish{ID: id, RestaurantID: restaurantID, Name: name, BasePrepSeconds: basePrepSeconds}, nil
}

// GetDish looks up one dish by id and restaurant.
func (r *DishRepo) GetDish(q Querier, restaurantID, dishID int64) (*models.Dish, error) {
	row := q.QueryRow(
		`SELECT id, restaurant_id, name, base_prep_seconds FROM dishes WHERE id = ? AND restaurant_id = ?`,
		dishID, restaurantID,
	)
	var d models.Dish
	if err := row.Scan(&d.ID, &d.RestaurantID, &d.Name, &d.BasePrepSeconds); err != nil {
		return nil, err
	}
	return &d, nil
}

// GetNeededEquipment returns the list of equipment types a dish needs
func (r *DishRepo) GetNeededEquipment(q Querier, dishID int64) ([]string, error) {
	rows, err := q.Query(`SELECT equipment_type FROM dish_equipment WHERE dish_id = ?`, dishID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		types = append(types, t)
	}
	return types, nil
}
