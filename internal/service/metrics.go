package service

import (
	"sync"
	"time"
)

// MetricsService defines the interface for metrics collection
type MetricsService interface {
	RecordRequest(endpoint, method string, statusCode int, duration time.Duration)
	GetMetrics() map[string]EndpointMetrics
}

// EndpointMetrics represents metrics for a specific endpoint
type EndpointMetrics struct {
	Requests   int64         `json:"requests"`
	Errors     int64         `json:"errors"`
	AvgLatency time.Duration `json:"avg_latency"`
	TotalTime  time.Duration `json:"total_time"`
	ErrorRate  float64       `json:"error_rate"`
}

// metricsService implements MetricsService with in-memory storage
type metricsService struct {
	mu      sync.RWMutex
	metrics map[string]*EndpointMetrics // key: "METHOD /path"
}

// NewMetricsService creates a new metrics service
func NewMetricsService() MetricsService {
	return &metricsService{
		metrics: make(map[string]*EndpointMetrics),
	}
}

// RecordRequest records a request for the given endpoint
func (m *metricsService) RecordRequest(endpoint, method string, statusCode int, duration time.Duration) {
	key := method + " " + endpoint

	m.mu.Lock()
	defer m.mu.Unlock()

	metric, exists := m.metrics[key]
	if !exists {
		metric = &EndpointMetrics{}
		m.metrics[key] = metric
	}

	// Update counters
	metric.Requests++
	metric.TotalTime += duration

	// Check if it's an error (4xx or 5xx)
	if statusCode >= 400 {
		metric.Errors++
	}

	// Calculate rolling average latency
	if metric.Requests == 1 {
		metric.AvgLatency = duration
	} else {
		// Weighted average: (old_avg * (n-1) + new) / n
		metric.AvgLatency = (metric.AvgLatency*time.Duration(metric.Requests-1) + duration) / time.Duration(metric.Requests)
	}

	// Calculate error rate
	metric.ErrorRate = float64(metric.Errors) / float64(metric.Requests) * 100.0
}

// GetMetrics returns current metrics for all endpoints
func (m *metricsService) GetMetrics() map[string]EndpointMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]EndpointMetrics)
	for key, metric := range m.metrics {
		result[key] = *metric // Return a copy
	}

	return result
}
