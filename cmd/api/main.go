package main

import (
	"context"
	"fmt"
	"log"

	"github.com/KroneStepan/medicine/internal/config"
	"github.com/KroneStepan/medicine/internal/handler"
	"github.com/KroneStepan/medicine/internal/repository"
	"github.com/KroneStepan/medicine/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found", err)
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}

}

func run() error {
	ctx := context.Background()

	config, err := config.Load()
	if err != nil {
		return fmt.Errorf("Failed to load config: %w", err)
	}

	pool, err := repository.NewPool(ctx, &config)
	if err != nil {
		return fmt.Errorf("Failed to connect DB: %w", err)
	}
	defer pool.Close()

	repository := repository.NewPostgresScheduleRepository(pool)
	service := service.NewScheduleService(repository, config.NextTakingsWindow)
	handler := handler.NewScheduleHandler(service)

	server := gin.Default()

	server.POST("/schedule", handler.Create)
	server.GET("/schedules", handler.GetSchedules)
	server.GET("/schedule", handler.GetSchedule)
	server.GET("/next_takings", handler.GetNextTakings)

	err = server.Run(":" + config.ServerPort)
	if err != nil {
		return fmt.Errorf("Failed to launch the server: %w", err)
	}
	return nil
}
