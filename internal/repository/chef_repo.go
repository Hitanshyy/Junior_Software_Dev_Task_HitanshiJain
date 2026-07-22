package repository

import (
	"database/sql"

	"moonwalk/internal/models"
)

type ChefRepo struct {
	DB *sql.DB
}

func NewChefRepo(db *sql.DB) *ChefRepo {
	return &ChefRepo{DB: db}
}

func (r *ChefRepo) AddChef(restaurantID int64, name string) (*models.Chef, error) {
	result, err := r.DB.Exec(
		`INSERT INTO chefs (restaurant_id, name, status) VALUES (?, ?, 'available')`,
		restaurantID, name,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Chef{ID: id, RestaurantID: restaurantID, Name: name, Status: "available"}, nil
}

// GetChefs returns every chef that belongs to a restaurant.
func (r *ChefRepo) GetChefs(q Querier, restaurantID int64) ([]models.Chef, error) {
	rows, err := q.Query(
		`SELECT id, restaurant_id, name, status FROM chefs WHERE restaurant_id = ?`, restaurantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chefs []models.Chef
	for rows.Next() {
		var c models.Chef
		if err := rows.Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Status); err != nil {
			return nil, err
		}
		chefs = append(chefs, c)
	}
	return chefs, nil
}

func (r *ChefRepo) SetChefStatus(tx *sql.Tx, chefID int64, status string) error {
	_, err := tx.Exec(`UPDATE chefs SET status = ? WHERE id = ?`, status, chefID)
	return err
}
