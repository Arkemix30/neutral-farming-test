package middleware

import (
	"time"

	"github.com/Arkemix30/neutral-farming-test/internal/service"
	"github.com/gin-gonic/gin"
)

// MetricsCollector returns a Gin middleware for collecting request metrics
func MetricsCollector(metricsService service.MetricsService) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Record metrics
		metricsService.RecordRequest(
			c.Request.URL.Path,
			c.Request.Method,
			c.Writer.Status(),
			duration,
		)
	}
}
