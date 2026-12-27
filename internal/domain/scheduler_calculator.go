package domain

import (
	"fmt"
	"time"
)

func GenerateDailyTakings(schedule Schedule, date time.Time, loc *time.Location) ([]Taking, error) {
	if loc == nil {
		loc = time.UTC
	}

	if schedule.IntervalMinutes < 60 || schedule.IntervalMinutes > 1440 {
		return []Taking{}, fmt.Errorf("interval must be between 60 and 1440 minutes, got %d", schedule.IntervalMinutes)
	}

	if schedule.DurationDays != nil && *schedule.DurationDays <= 0 {
		return []Taking{}, fmt.Errorf("duration days must be positive, got %d", *schedule.DurationDays)
	}

	startDay := dayStart(schedule.StartedDate, loc)
	requestedDay := dayStart(date, loc)

	if requestedDay.Before(startDay) {
		return []Taking{}, nil
	}

	var lastDay time.Time
	hasLastDay := schedule.DurationDays != nil
	if hasLastDay {
		lastDay = startDay.AddDate(0, 0, *schedule.DurationDays-1)
		if requestedDay.After(lastDay) {
			return []Taking{}, nil
		}
	}

	dayStartTime := time.Date(
		requestedDay.Year(), requestedDay.Month(), requestedDay.Day(),
		8, 0, 0, 0, loc,
	)
	dayEndTime := time.Date(
		requestedDay.Year(), requestedDay.Month(), requestedDay.Day(),
		22, 0, 0, 0, loc,
	)

	firstTaking := time.Date(
		startDay.Year(), startDay.Month(), startDay.Day(),
		8, 0, 0, 0, loc,
	)

	result := make([]Taking, 0)
	ideal := firstTaking
	interval := time.Duration(schedule.IntervalMinutes) * time.Minute

	for {
		rounded := roundUpTo15Min(ideal)

		if rounded.After(dayEndTime) {
			break
		}

		if !rounded.Before(dayStartTime) && sameDay(rounded, requestedDay, loc) {
			result = append(result, Taking{
				PlannedAt: rounded,
			})
		}

		ideal = ideal.Add(interval)
	}

	return result, nil
}

func dayStart(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func sameDay(a, b time.Time, loc *time.Location) bool {
	a, b = a.In(loc), b.In(loc)
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func roundUpTo15Min(t time.Time) time.Time {
	if t.Second() != 0 || t.Nanosecond() != 0 {
		t = t.Truncate(time.Minute).Add(time.Minute)
	} else {
		t = t.Truncate(time.Minute)
	}

	rem := t.Minute() % 15
	if rem == 0 {
		return t
	}
	return t.Add(time.Duration(15-rem) * time.Minute)
}