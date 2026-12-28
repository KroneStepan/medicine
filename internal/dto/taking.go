package dto

import "time"

type TakingResponse struct {
	ScheduleID     int       `json:"schedule_id"`
	MedicationName string    `json:"medication_name"`
	PlannedAt      time.Time `json:"planned_at"`
}

// GET /next_takings?user_id= server->user
type NextTakingsResponse struct {
	Takings []TakingResponse `json:"takings"`
}
