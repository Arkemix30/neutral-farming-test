package main

import (
	"github.com/Arkemix30/neutral-farming-test/internal/config"
	"github.com/Arkemix30/neutral-farming-test/internal/controller"
	"github.com/Arkemix30/neutral-farming-test/internal/middleware"
	"github.com/Arkemix30/neutral-farming-test/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	logrus.Info("=== MAIN FUNCTION STARTED ===")
	defer func() {
		if r := recover(); r != nil {
			logrus.Fatalf("Application panicked during startup: %v", r)
		}
	}()

	logrus.Info("Irrigation Analytics Service starting...")

	// Load configuration
	logrus.Info("Loading configuration...")
	cfg := config.Load()
	logrus.Infof("Configuration loaded, port: %s", cfg.Port)
	logrus.Infof("Database URL: %s", cfg.DatabaseURL)

	// Initialize database
	logrus.Info("Initializing database...")
	db, err := config.InitDB(cfg.DatabaseURL)
	if err != nil {
		logrus.Fatalf("Failed to initialize database: %v", err)
	}
	logrus.Info("Database initialized successfully")

	// Initialize services
	logrus.Info("Initializing services...")
	metricsService := service.NewMetricsService()
	logrus.Info("Services initialized successfully")

	// Initialize Gin router
	logrus.Info("Initializing Gin router...")
	r := gin.Default()

	// Add middleware (order matters: logging should be first, error handling last)
	r.Use(middleware.RequestLogger())
	r.Use(middleware.MetricsCollector(metricsService))
	r.Use(middleware.ErrorHandler())

	// Setup routes
	logrus.Info("Setting up routes...")
	healthCtrl := controller.NewHealthController()
	metricsCtrl := controller.NewMetricsController(metricsService)
	logrus.Info("Creating analytics controller...")
	analyticsCtrl := controller.NewAnalyticsController(db)
	logrus.Info("Controllers created successfully")

	r.GET("/health", healthCtrl.HealthCheck)
	r.GET("/metrics", metricsCtrl.GetMetrics)
	r.GET("/v1/farms/:farm_id/irrigation/analytics", analyticsCtrl.GetIrrigationAnalytics)
	logrus.Info("Routes registered")

	// Start server
	logrus.Infof("Starting server on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}
