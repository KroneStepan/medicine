package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/KroneStepan/medicine/internal/domain"
	"github.com/jackc/pgx/v5"
)

type PostgresScheduleRepository struct {
	pool *Pool
}

func NewPostgresScheduleRepository(pool *Pool) *PostgresScheduleRepository {
	return &PostgresScheduleRepository{pool: pool}
}

func (r *PostgresScheduleRepository) Create(ctx context.Context, schedule domain.Schedule) (int, error) {
	query := `insert into schedules (user_id, medication_name, interval_minutes, started_date, duration_days)
	values ($1, $2, $3, $4, $5)
	returning id`

	var id int

	err := r.pool.QueryRow(
		ctx, query, schedule.UserID, schedule.MedicationName,
		schedule.IntervalMinutes, schedule.StartedDate, schedule.DurationDays).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create query schedule failed: %w", err)
	}

	return id, nil
}

func (r *PostgresScheduleRepository) GetIDsByUserID(ctx context.Context, userID int) ([]int, error) {
	query := `select id from schedules where user_id=$1`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return []int{}, fmt.Errorf("GetIDsByUserID query failed: %w", err)
	}
	defer rows.Close()

	ids := make([]int, 0)
	var id int

	for rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return []int{}, fmt.Errorf("rows.Next failed: %w", err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return []int{}, fmt.Errorf("rows.Err failed: %w", err)
	}

	return ids, nil
}

func (r *PostgresScheduleRepository) GetByIDs(ctx context.Context, userID, scheduleID int) (domain.Schedule, error) {
	query := `select * from schedules where user_id=$1 and id=$2`

	var result domain.Schedule

	err := r.pool.QueryRow(ctx, query, userID, scheduleID).Scan(
		&result.ID,
		&result.UserID,
		&result.MedicationName,
		&result.IntervalMinutes,
		&result.StartedDate,
		&result.DurationDays,
		&result.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Schedule{}, fmt.Errorf("GetByIDs QueryRow failed, no row founded: %w", err)
		}
		return domain.Schedule{}, fmt.Errorf("GetByIDs QueryRow failed: %w", err)
	}

	return result, nil
}

func (r *PostgresScheduleRepository) GetByUserID(ctx context.Context, userID int) ([]domain.Schedule, error) {
	query := `select * from schedules where user_id=$1`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return []domain.Schedule{}, fmt.Errorf("GetByUserID Query failed: %w", err)
	}
	defer rows.Close()

	results := make([]domain.Schedule, 0)
	var schedule domain.Schedule

	for rows.Next() {
		if err := rows.Scan(
			&schedule.ID, &schedule.UserID, &schedule.MedicationName, &schedule.IntervalMinutes,
			&schedule.StartedDate, &schedule.DurationDays, &schedule.CreatedAt,
		); err != nil {
			return []domain.Schedule{}, fmt.Errorf("GetByUseID rows.Next failed: %w", err)
		}
		results = append(results, schedule)
	}

	if err := rows.Err(); err != nil {
		return []domain.Schedule{}, fmt.Errorf("GetByUserID rows.Err failed: %w", err)
	}

	return results, nil
}
