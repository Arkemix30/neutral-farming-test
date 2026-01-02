package controller

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/Arkemix30/neutral-farming-test/internal/repository"
	"github.com/Arkemix30/neutral-farming-test/internal/service"
	"net/http"
)

// HealthController handles health check endpoints
type HealthController struct{}

// NewHealthController creates a new health controller
func NewHealthController() *HealthController {
	return &HealthController{}
}

// HealthCheck handles GET /health
func (h *HealthController) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

// AggregationType represents the supported aggregation levels
type AggregationType string

const (
	AggregationDaily   AggregationType = "daily"
	AggregationWeekly  AggregationType = "weekly"
	AggregationMonthly AggregationType = "monthly"
)

// AnalyticsController handles irrigation analytics endpoints
type AnalyticsController struct {
	service service.IrrigationAnalyticsService
}

// NewAnalyticsController creates a new analytics controller
func NewAnalyticsController(db *gorm.DB) *AnalyticsController {
	logrus.Info("Creating irrigation analytics repository...")
	repo := repository.NewIrrigationAnalyticsRepository(db)
	logrus.Info("Repository created successfully")

	logrus.Info("Creating irrigation analytics service...")
	svc := service.NewIrrigationAnalyticsService(repo)
	logrus.Info("Service created successfully")

	return &AnalyticsController{service: svc}
}

// GetIrrigationAnalytics handles GET /v1/farms/{farm_id}/irrigation/analytics
func (a *AnalyticsController) GetIrrigationAnalytics(c *gin.Context) {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		logrus.WithFields(logrus.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"query":      c.Request.URL.RawQuery,
			"duration":   duration,
			"status":     c.Writer.Status(),
			"user_agent": c.Request.UserAgent(),
		}).Info("Analytics request completed")
	}()

	// Parse and validate farm_id
	farmIDStr := c.Param("farm_id")
	farmID, err := strconv.ParseUint(farmIDStr, 10, 32)
	if err != nil {
		logrus.WithError(err).WithField("farm_id", farmIDStr).Warn("Invalid farm_id parameter")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid farm_id",
			"message": "farm_id must be a positive integer",
		})
		return
	}

	// Check if farm exists
	exists, err := a.service.FarmExists(uint(farmID))
	if err != nil {
		logrus.WithError(err).WithField("farm_id", farmID).Error("Database error checking farm existence")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Internal server error",
			"message": "Failed to verify farm existence",
		})
		return
	}
	if !exists {
		logrus.WithField("farm_id", farmID).Warn("Farm not found")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Farm not found",
			"message": "The specified farm does not exist",
		})
		return
	}

	// Parse query parameters
	req, err := a.parseAndValidateQueryParams(c)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"farm_id": farmID,
			"query":   c.Request.URL.RawQuery,
		}).Warn("Invalid query parameters")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid query parameters",
			"message": err.Error(),
		})
		return
	}

	// Call service layer for analytics calculation
	response, err := a.service.GetAnalytics(uint(farmID), req.StartDate, req.EndDate, req.SectorID, string(req.Aggregation))
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			"farm_id":     farmID,
			"start_date":  req.StartDate,
			"end_date":    req.EndDate,
			"sector_id":   req.SectorID,
			"aggregation": req.Aggregation,
		}).Error("Failed to get analytics")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Internal server error",
			"message": "Failed to retrieve analytics data",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// AnalyticsRequest represents the validated query parameters
type AnalyticsRequest struct {
	StartDate   time.Time
	EndDate     time.Time
	SectorID    *uint
	Aggregation AggregationType
}

// parseAndValidateQueryParams parses and validates query parameters
func (a *AnalyticsController) parseAndValidateQueryParams(c *gin.Context) (*AnalyticsRequest, error) {
	req := &AnalyticsRequest{}

	// Parse start_date and end_date
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	var startDate, endDate time.Time
	var err error

	if startDateStr == "" || endDateStr == "" {
		// Default to last month of available data
		latestDate, err := a.service.GetLatestDataDate()
		if err != nil || latestDate.IsZero() {
			// Fallback to last 30 days if no data found
			endDate = time.Now().UTC()
			startDate = endDate.AddDate(0, 0, -30)
		} else {
			// Use the last month of available data
			endDate = *latestDate
			startDate = endDate.AddDate(0, -1, 0) // One month back from latest date
		}
	} else {
		// Parse provided dates
		startDate, err = time.Parse(time.RFC3339, startDateStr)
		if err != nil {
			return nil, errors.New("start_date must be in RFC3339 format (e.g., 2024-01-01T00:00:00Z)")
		}

		endDate, err = time.Parse(time.RFC3339, endDateStr)
		if err != nil {
			return nil, errors.New("end_date must be in RFC3339 format (e.g., 2024-01-31T23:59:59Z)")
		}

		// Ensure dates are in UTC
		startDate = startDate.UTC()
		endDate = endDate.UTC()
	}

	// Validate date range
	if startDate.After(endDate) {
		return nil, errors.New("start_date must be before or equal to end_date")
	}

	// Parse sector_id (optional)
	sectorIDStr := c.Query("sector_id")
	if sectorIDStr != "" {
		sectorID, err := strconv.ParseUint(sectorIDStr, 10, 32)
		if err != nil {
			return nil, errors.New("sector_id must be a positive integer")
		}
		sid := uint(sectorID)
		req.SectorID = &sid
	}

	// Parse aggregation (optional, default: daily)
	aggregationStr := strings.ToLower(c.Query("aggregation"))
	if aggregationStr == "" {
		aggregationStr = "daily"
	}

	switch aggregationStr {
	case "daily":
		req.Aggregation = AggregationDaily
	case "weekly":
		req.Aggregation = AggregationWeekly
	case "monthly":
		req.Aggregation = AggregationMonthly
	default:
		return nil, errors.New("aggregation must be one of: daily, weekly, monthly")
	}

	req.StartDate = startDate
	req.EndDate = endDate

	return req, nil
}
