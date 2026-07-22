package repository

import (
	"database/sql"

	"moonwalk/internal/models"
)

type EquipmentRepo struct {
	DB *sql.DB
}

func NewEquipmentRepo(db *sql.DB) *EquipmentRepo {
	return &EquipmentRepo{DB: db}
}

func (r *EquipmentRepo) AddEquipment(restaurantID int64, equipType string) (*models.Equipment, error) {
	result, err := r.DB.Exec(
		`INSERT INTO equipment (restaurant_id, type, status) VALUES (?, ?, 'available')`,
		restaurantID, equipType,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Equipment{ID: id, RestaurantID: restaurantID, Type: equipType, Status: "available"}, nil
}

// GetEquipment returns every piece of equipment a restaurant has.
func (r *EquipmentRepo) GetEquipment(q Querier, restaurantID int64) ([]models.Equipment, error) {
	rows, err := q.Query(
		`SELECT id, restaurant_id, type, status FROM equipment WHERE restaurant_id = ?`, restaurantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Equipment
	for rows.Next() {
		var e models.Equipment
		if err := rows.Scan(&e.ID, &e.RestaurantID, &e.Type, &e.Status); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, nil
}
