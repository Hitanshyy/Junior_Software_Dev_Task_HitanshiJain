package repository

import (
	"database/sql"
	"time"

	"moonwalk/internal/models"
)

type RestaurantRepo struct {
	DB *sql.DB
}

func NewRestaurantRepo(db *sql.DB) *RestaurantRepo {
	return &RestaurantRepo{DB: db}
}

func (r *RestaurantRepo) CreateRestaurant(name string, strategy string) (*models.Restaurant, error) {
	now := time.Now()
	result, err := r.DB.Exec(
		`INSERT INTO restaurants (name, default_strategy, created_at) VALUES (?, ?, ?)`,
		name, strategy, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Restaurant{ID: id, Name: name, DefaultStrategy: strategy, CreatedAt: now}, nil
}

// GetRestaurant looks up one restaurant by id
func (r *RestaurantRepo) GetRestaurant(q Querier, id int64) (*models.Restaurant, error) {
	row := q.QueryRow(
		`SELECT id, name, default_strategy, created_at FROM restaurants WHERE id = ?`, id,
	)
	var rest models.Restaurant
	if err := row.Scan(&rest.ID, &rest.Name, &rest.DefaultStrategy, &rest.CreatedAt); err != nil {
		return nil, err
	}
	return &rest, nil
}
