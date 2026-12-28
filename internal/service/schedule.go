package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/KroneStepan/medicine/internal/domain"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule domain.Schedule) (int, error)
	GetIDsByUserID(ctx context.Context, userID int) ([]int, error)
	GetByIDs(ctx context.Context, userID, scheduleID int) (domain.Schedule, error)
	GetByUserID(ctx context.Context, userID int) ([]domain.Schedule, error)
}

type ScheduleService struct {
	repo              ScheduleRepository
	nextTakingsWindow time.Duration
}

func NewScheduleService(repo ScheduleRepository, nextTakingsWindow time.Duration) *ScheduleService {
	return &ScheduleService{repo: repo, nextTakingsWindow: nextTakingsWindow}
}

func (s *ScheduleService) CreateSchedule(ctx context.Context, schedule domain.Schedule) (int, error) {
	schedule.MedicationName = strings.TrimSpace(schedule.MedicationName)

	if schedule.StartedDate.IsZero() {
		schedule.StartedDate = time.Now()
	}
	t := schedule.StartedDate
	schedule.StartedDate = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)

	if err := schedule.Validate(); err != nil {
		return 0, fmt.Errorf("schedule validation method failed: %w", err)
	}

	return s.repo.Create(ctx, schedule)
}

func (s *ScheduleService) GetSchedules(ctx context.Context, userID int) ([]int, error) {
	if userID <= 0 {
		return []int{}, fmt.Errorf("userID is <= 0")
	}

	ids, err := s.repo.GetIDsByUserID(ctx, userID)
	if err != nil {
		return []int{}, fmt.Errorf("GetIDsByUserID is failed: %w", err)
	}

	if ids == nil {
		ids = []int{}
	}

	return ids, nil
}

func (s *ScheduleService) GetSchedule(ctx context.Context, userID, scheduleID int) (domain.Schedule, []domain.Taking, error) {
	if userID <= 0 {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("userID <= 0")
	}

	if scheduleID <= 0 {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("scheduleID <= 0")
	}

	schedule, err := s.repo.GetByIDs(ctx, userID, scheduleID)
	if err != nil {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("GetByID failed: %w", err)
	}

	today := time.Now()
	takings, err := domain.GenerateDailyTakings(schedule, today)
	if err != nil {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("GenerateDailyTakings is failed: %w", err)
	}

	return schedule, takings, nil
}

func (s *ScheduleService) GetNextTakings(ctx context.Context, userID int) ([]domain.Taking, error) {
	if userID <= 0 {
		return []domain.Taking{}, fmt.Errorf("userID <= 0")
	}

	if s.nextTakingsWindow <= 0 {
		return []domain.Taking{}, fmt.Errorf("nextTakingsWindow is <= 0")
	}

	now := time.Now()
	borderTime := now.Add(s.nextTakingsWindow)

	schedules, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return []domain.Taking{}, fmt.Errorf("GetByUserID method is failed: %w", err)
	}

	result := make([]domain.Taking, 0)
	startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	endDate := time.Date(borderTime.Year(), borderTime.Month(), borderTime.Day(), 0, 0, 0, 0, time.Local)

	for _, schedule := range schedules {
		for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
			takings, err := domain.GenerateDailyTakings(schedule, date)
			if err != nil {
				return []domain.Taking{}, fmt.Errorf("GenerateDailyTakings is failed: %w", err)
			}

			for _, taking := range takings {
				if taking.PlannedAt.Before(now) || taking.PlannedAt.After(borderTime) {
					continue
				}
				taking.ScheduleID = schedule.ID
				taking.MedicationName = schedule.MedicationName
				result = append(result, taking)
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].PlannedAt.Before(result[j].PlannedAt)
	})

	return result, nil
}
