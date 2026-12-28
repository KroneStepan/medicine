package dto

import "time"

// POST /schedule user->server
type CreateScheduleRequest struct {
	UserID          int    `json:"user_id" binding:"required"`
	MedicationName  string `json:"medication_name" binding:"required"`
	IntervalMinutes int    `json:"interval_minutes" binding:"required,min=60,max=1440"`
	DurationDays    *int   `json:"duration_days" binding:"omietmpty,gt=0"`
}

// POST /schedule server->user
type CreateScheduleResponse struct {
	ScheduleID int `json:"schedule_id"`
}

// GET /schedules?user_id= user->server
// GET /next_takings?user_id= user->server
type GetSchedulesQuery struct {
	UserID int `form:"user_id" binding:"required,gt=0"`
}

// GET /schedules?user_id= server->user
type ScheduleIDsResponse struct {
	ScheduleIDs []int `json:"schedule_ids"`
}

// GET /schedule?user_id=&schedule_id= user->server
type GetScheduleQuery struct {
	UserID     int `form:"user_id" binding:"required,gt=0"`
	ScheduleID int `form:"schedule_id" binding:"required,gt=0"`
}

// GET /schedule?user_id&schedule_id= server->user
type ScheduleResponse struct {
	ScheduleID      int              `json:"schedule_id"`
	UserID          int              `json:"user_id"`
	MedicationName  string           `json:"medication_name"`
	IntervalMinutes int              `json:"interval_minutes"`
	DurationDays    *int             `json:"duration_days"`
	StartedDate     time.Time        `json:"started_at"`
	Takings         []TakingResponse `json:"takings"`
}
