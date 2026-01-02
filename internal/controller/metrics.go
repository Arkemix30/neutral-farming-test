package controller

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Arkemix30/neutral-farming-test/internal/service"
)

// MetricsController handles metrics endpoints
type MetricsController struct {
	metricsService service.MetricsService
}

// NewMetricsController creates a new metrics controller
func NewMetricsController(metricsService service.MetricsService) *MetricsController {
	return &MetricsController{
		metricsService: metricsService,
	}
}

// GetMetrics handles GET /metrics
func (m *MetricsController) GetMetrics(c *gin.Context) {
	metrics := m.metricsService.GetMetrics()

	// Convert duration to milliseconds for JSON
	response := make(map[string]interface{})
	for key, metric := range metrics {
		response[key] = map[string]interface{}{
			"requests":       metric.Requests,
			"errors":         metric.Errors,
			"avg_latency_ms": metric.AvgLatency.Milliseconds(),
			"error_rate":     metric.ErrorRate,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"metrics":   response,
		"timestamp": time.Now().UTC(),
	})
}
