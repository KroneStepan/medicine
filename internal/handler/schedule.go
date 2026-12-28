package handler

import (
	"context"
	"net/http"

	"github.com/KroneStepan/medicine/internal/domain"
	"github.com/KroneStepan/medicine/internal/dto"
	"github.com/gin-gonic/gin"
)

type ScheduleService interface {
	CreateSchedule(ctx context.Context, schedule domain.Schedule) (int, error)
	GetSchedules(ctx context.Context, userID int) ([]int, error)
	GetSchedule(ctx context.Context, userID, scheduleID int) (domain.Schedule, []domain.Taking, error)
	GetNextTakings(ctx context.Context, userID int) ([]domain.Taking, error)
}

type ScheduleHandler struct {
	service ScheduleService
}

func NewScheduleHandler(service ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{service: service}
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	var req dto.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	schedule := domain.Schedule{
		UserID:          req.UserID,
		MedicationName:  req.MedicationName,
		IntervalMinutes: req.IntervalMinutes,
		DurationDays:    req.DurationDays,
	}

	id, err := h.service.CreateSchedule(c.Request.Context(), schedule)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.CreateScheduleResponse{ScheduleID: id})
}

func (h *ScheduleHandler) GetSchedules(c *gin.Context) {
	var req dto.GetSchedulesQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.GetSchedules(c.Request.Context(), req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ScheduleIDsResponse{ScheduleIDs: result})
}

func (h *ScheduleHandler) GetSchedule(c *gin.Context) {
	var req dto.GetScheduleQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	schedule, takings, err := h.service.GetSchedule(c.Request.Context(), req.UserID, req.ScheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resultTakings := make([]dto.TakingResponse, 0, len(takings))
	for _, taking := range takings {
		resultTakings = append(resultTakings, dto.TakingResponse{
			ScheduleID:     schedule.ID,
			MedicationName: schedule.MedicationName,
			PlannedAt:      taking.PlannedAt,
		})
	}

	resultSchedule := dto.ScheduleResponse{
		ScheduleID:      schedule.ID,
		UserID:          schedule.UserID,
		MedicationName:  schedule.MedicationName,
		IntervalMinutes: schedule.IntervalMinutes,
		DurationDays:    schedule.DurationDays,
		StartedDate:     schedule.StartedDate,
		Takings: resultTakings,
	}

	c.JSON(http.StatusOK, resultSchedule)
}

func (h *ScheduleHandler) GetNextTakings(c *gin.Context) {
	var req dto.GetSchedulesQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	takings, err := h.service.GetNextTakings(c.Request.Context(), req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resultTakings := make([]dto.TakingResponse, 0, len(takings))

	for _, taking := range takings {
		resultTakings = append(resultTakings, dto.TakingResponse{
			ScheduleID: taking.ScheduleID,
			MedicationName: taking.MedicationName,
			PlannedAt: taking.PlannedAt,
		})
	}


	c.JSON(http.StatusOK, dto.NextTakingsResponse{Takings: resultTakings})
}