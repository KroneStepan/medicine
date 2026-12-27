package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/KroneStepan/medicine/internal/domain"
)

type ScheduleRepository interface {
	Create(schedule domain.Schedule) (int, error)
	GetIDsByUserID(userID int) ([]int, error)
	GetByID(userID, scheduleID int) (domain.Schedule, error)
	GetByUserID(userID int) ([]domain.Schedule, error)
}

type ScheduleService struct {
	repo              ScheduleRepository
	loc               *time.Location
	nextTakingsWindow time.Duration
}

func NewScheduleService(repo ScheduleRepository, loc *time.Location, nextTakingsWindow time.Duration) *ScheduleService {
	if loc == nil {
		loc = time.UTC
	}
	return &ScheduleService{repo: repo, loc: loc, nextTakingsWindow: nextTakingsWindow}
}

func (s *ScheduleService) CreateSchedule(schedule domain.Schedule) (int, error) {
	schedule.MedicationName = strings.TrimSpace(schedule.MedicationName)

	if schedule.StartedDate.IsZero() {
		schedule.StartedDate = time.Now().In(s.loc)
	}
	t := schedule.StartedDate.In(s.loc)
	schedule.StartedDate = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, s.loc)

	if err := schedule.Validate(); err != nil {
		return 0, fmt.Errorf("schedule validation method failed: %w", err)
	}

	return s.repo.Create(schedule)
}

func (s *ScheduleService) GetSchedules(userID int) ([]int, error) {
	if userID <= 0 {
		return []int{}, fmt.Errorf("userID is <= 0")
	}

	ids, err := s.repo.GetIDsByUserID(userID)
	if err != nil {
		return []int{}, fmt.Errorf("GetIDsByUserID is failed: %w", err)
	}

	if ids == nil {
		ids = []int{}
	}

	return ids, nil
}

func (s *ScheduleService) GetSchedule(userID, scheduleID int) (domain.Schedule, []domain.Taking, error) {
	if userID <= 0 {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("userID <= 0")
	}

	if scheduleID <= 0 {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("scheduleID <= 0")
	}

	schedule, err := s.repo.GetByID(userID, scheduleID)
	if err != nil {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("GetByID failed: %w", err)
	}

	today := time.Now().In(s.loc)
	takings, err := domain.GenerateDailyTakings(schedule, today, s.loc)
	if err != nil {
		return domain.Schedule{}, []domain.Taking{}, fmt.Errorf("GenerateDailyTakings is failed: %w", err)
	}

	return schedule, takings, nil
}

func (s *ScheduleService) GetNextTakings(userID int) ([]domain.Taking, error) {
	
}