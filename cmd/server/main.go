package main

import (
	"github.com/Arkemix30/neutral-farming-test/internal/config"
	"github.com/Arkemix30/neutral-farming-test/internal/controller"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	logrus.Info("Irrigation Analytics Service starting...")

	// Load configuration
	cfg := config.Load()

	// Initialize database
	_, err := config.InitDB(cfg.DatabaseURL)
	if err != nil {
		logrus.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize Gin router
	r := gin.Default()

	// Setup routes
	healthCtrl := controller.NewHealthController()
	r.GET("/health", healthCtrl.HealthCheck)

	// Start server
	logrus.Infof("Starting server on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}
