package repository

import (
	"database/sql"
	"time"

	"moonwalk/internal/models"
)

type LogRepo struct {
	DB *sql.DB
}

func NewLogRepo(db *sql.DB) *LogRepo {
	return &LogRepo{DB: db}
}


func (r *LogRepo) WriteLog(tx *sql.Tx, log models.ExecutionLog) error {
	_, err := tx.Exec(
		`INSERT INTO execution_logs
		 (order_id, restaurant_id, calculated_at, estimated_seconds, elapsed_seconds_at_calc,
		  order_status, algorithm_used, queue_position, assigned_chef_id, metadata)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		log.OrderID, log.RestaurantID, time.Now(), log.EstimatedSeconds, log.ElapsedSecondsAtCalc,
		log.OrderStatus, log.AlgorithmUsed, log.QueuePosition, log.AssignedChefID, log.Metadata,
	)
	return err
}

func (r *LogRepo) GetLogs(orderID int64) ([]models.ExecutionLog, error) {
	rows, err := r.DB.Query(
		`SELECT id, order_id, restaurant_id, calculated_at, estimated_seconds, elapsed_seconds_at_calc,
		        order_status, algorithm_used, queue_position, assigned_chef_id, metadata
		 FROM execution_logs WHERE order_id = ? ORDER BY calculated_at ASC`,
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ExecutionLog
	for rows.Next() {
		var l models.ExecutionLog
		if err := rows.Scan(&l.ID, &l.OrderID, &l.RestaurantID, &l.CalculatedAt, &l.EstimatedSeconds,
			&l.ElapsedSecondsAtCalc, &l.OrderStatus, &l.AlgorithmUsed, &l.QueuePosition, &l.AssignedChefID, &l.Metadata); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}
