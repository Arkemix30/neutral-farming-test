package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/Arkemix30/neutral-farming-test/internal/model"
)

// ErrorHandler returns a Gin middleware for centralized error handling
func ErrorHandler() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, err interface{}) {
		// Generate request ID if not already present
		requestID := c.GetString("request_id")
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set("request_id", requestID)
		}

		// Log the panic with stack trace
		logrus.WithFields(logrus.Fields{
			"request_id": requestID,
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"panic":      err,
			"stack":      string(debug.Stack()),
		}).Error("Application panic recovered")

		// Return generic 500 error
		appErr := model.NewInternalError("An unexpected error occurred", map[string]interface{}{
			"request_id": requestID,
		})

		c.JSON(appErr.StatusCode, appErr)
	})
}

// ErrorResponse sends a structured error response
func ErrorResponse(c *gin.Context, err error) {
	// Get or generate request ID
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = uuid.New().String()
		c.Set("request_id", requestID)
	}

	// Check if it's already an AppError
	if appErr, ok := err.(*model.AppError); ok {
		appErr.RequestID = requestID

		// Add debug info in development mode
		if gin.Mode() == gin.DebugMode {
			if appErr.Details == nil {
				appErr.Details = make(map[string]interface{})
			}
			appErr.Details["debug"] = true
			appErr.Details["method"] = c.Request.Method
			appErr.Details["path"] = c.Request.URL.Path
		}

		c.JSON(appErr.StatusCode, appErr)
		return
	}

	// For unknown errors, wrap in InternalError
	appErr := model.NewInternalError("An unexpected error occurred", map[string]interface{}{
		"request_id":     requestID,
		"original_error": err.Error(),
	})

	c.JSON(appErr.StatusCode, appErr)
}
