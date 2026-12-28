package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Schedule struct {
	ID              int
	UserID          int
	MedicationName  string
	IntervalMinutes int
	StartedDate     time.Time
	DurationDays    *int
	CreatedAt       time.Time
}

func (s Schedule) Validate() error {
	name := strings.TrimSpace(s.MedicationName)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return errors.New("medicationName must not be empty and must be at most 100 characters")
	}

	if s.IntervalMinutes < 60 || s.IntervalMinutes > 1440 {
		return fmt.Errorf("intervalMinutes must be between 60 and 1440, got %d", s.IntervalMinutes)
	}

	if s.DurationDays != nil && *s.DurationDays <= 0 {
		return fmt.Errorf("durationDays must be positive when set, got %d", *s.DurationDays)
	}

	if s.UserID <= 0 {
		return fmt.Errorf("userID must be positive, got %d", s.UserID)
	}

	if s.StartedDate.IsZero() {
		return errors.New("startedDate must be set")
	}

	return nil
}
