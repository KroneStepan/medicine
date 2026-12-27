package domain

import "time"

type Taking struct {
	ScheduleID     int
	MedicationName string
	PlannedAt      time.Time
}
