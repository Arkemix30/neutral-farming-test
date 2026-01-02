package middleware

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// RequestLogger returns a Gin middleware for enhanced console request logging
func RequestLogger() gin.HandlerFunc {
	// Color schemes for different log levels
	requestColor := color.New(color.FgCyan, color.Bold)
	successColor := color.New(color.FgGreen, color.Bold)
	warningColor := color.New(color.FgYellow, color.Bold)
	errorColor := color.New(color.FgRed, color.Bold)
	infoColor := color.New(color.FgBlue)

	return func(c *gin.Context) {
		// Generate request ID
		requestID := uuid.New().String()
		c.Set("request_id", requestID)

		// Record start time
		start := time.Now()

		// Get current time for display
		now := time.Now().Format("15:04:05")

		// Extract query parameters count for logging
		queryCount := len(c.Request.URL.Query())

		// Log request start with emoji and color
		requestMsg := fmt.Sprintf("🚀 [%s] %s %s", now, c.Request.Method, c.Request.URL.Path)
		if queryCount > 0 {
			requestMsg += fmt.Sprintf(" (%d params)", queryCount)
		}
		requestMsg += fmt.Sprintf(" (req_id: %s)", requestID[:8])

		// Output colored request log
		requestColor.Println(requestMsg)

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Get response status
		statusCode := c.Writer.Status()

		// Extract result counts from context (set by controllers)
		resultCount := c.GetInt("result_count")

		// Format response message
		responseMsg := fmt.Sprintf("✅ [%s] %d %s (%dms",
			now,
			statusCode,
			getStatusText(statusCode),
			duration.Milliseconds())

		if resultCount > 0 {
			responseMsg += fmt.Sprintf(", %d records", resultCount)
		}
		responseMsg += fmt.Sprintf(") for %s %s", c.Request.Method, c.Request.URL.Path)

		// Choose color based on status code
		var coloredMsg string
		switch {
		case statusCode >= 500:
			coloredMsg = errorColor.Sprintf("❌ [%s] %d %s (%dms) for %s %s",
				now, statusCode, getStatusText(statusCode), duration.Milliseconds(),
				c.Request.Method, c.Request.URL.Path)
		case statusCode >= 400:
			coloredMsg = warningColor.Sprintf("⚠️  [%s] %d %s (%dms) for %s %s",
				now, statusCode, getStatusText(statusCode), duration.Milliseconds(),
				c.Request.Method, c.Request.URL.Path)
		case statusCode >= 200:
			coloredMsg = successColor.Sprintf("✅ [%s] %d %s (%dms", now, statusCode, getStatusText(statusCode), duration.Milliseconds())
			if resultCount > 0 {
				coloredMsg += successColor.Sprintf(", %d records", resultCount)
			}
			coloredMsg += successColor.Sprintf(") for %s %s", c.Request.Method, c.Request.URL.Path)
		default:
			coloredMsg = infoColor.Sprintf("ℹ️  [%s] %d %s (%dms) for %s %s",
				now, statusCode, getStatusText(statusCode), duration.Milliseconds(),
				c.Request.Method, c.Request.URL.Path)
		}

		fmt.Println(coloredMsg)

		// Still log structured data to logrus for log aggregation (without colors)
		logEntry := logrus.WithFields(logrus.Fields{
			"request_id":   requestID,
			"method":       c.Request.Method,
			"path":         c.Request.URL.Path,
			"status_code":  statusCode,
			"duration_ms":  duration.Milliseconds(),
			"result_count": resultCount,
			"query_count":  queryCount,
			"user_agent":   c.Request.UserAgent(),
			"remote_addr":  c.ClientIP(),
		})

		// Log based on status code
		if statusCode >= 500 {
			logEntry.Error("Request completed with server error")
		} else if statusCode >= 400 {
			logEntry.Warn("Request completed with client error")
		} else {
			logEntry.Info("Request completed successfully")
		}
	}
}

// getStatusText returns human-readable status text
func getStatusText(statusCode int) string {
	switch statusCode {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 409:
		return "Conflict"
	case 422:
		return "Unprocessable Entity"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	default:
		if statusCode >= 200 && statusCode < 300 {
			return "Success"
		} else if statusCode >= 300 && statusCode < 400 {
			return "Redirect"
		} else if statusCode >= 400 && statusCode < 500 {
			return "Client Error"
		} else if statusCode >= 500 {
			return "Server Error"
		}
		return "Unknown"
	}
}
