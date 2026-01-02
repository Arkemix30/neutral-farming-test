package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type AnalyticsServiceTestSuite struct {
	suite.Suite
}

func (suite *AnalyticsServiceTestSuite) TestCalculatePercentChange() {
	tests := []struct {
		name     string
		current  float64
		previous float64
		expected float64
	}{
		{
			name:     "normal case - increase",
			current:  120,
			previous: 100,
			expected: 20,
		},
		{
			name:     "normal case - decrease",
			current:  80,
			previous: 100,
			expected: -20,
		},
		{
			name:     "division by zero - previous is zero, current non-zero",
			current:  50,
			previous: 0,
			expected: 100, // infinite growth
		},
		{
			name:     "division by zero - both zero",
			current:  0,
			previous: 0,
			expected: 0, // no change
		},
		{
			name:     "both non-zero, same value",
			current:  100,
			previous: 100,
			expected: 0,
		},
		{
			name:     "decimal values",
			current:  1.5,
			previous: 1.0,
			expected: 50,
		},
		{
			name:     "negative values",
			current:  -50,
			previous: -100,
			expected: -50.0, // ( -50 - (-100) ) / (-100) * 100 = 50 / -100 * 100 = -50
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			result := calculatePercentChange(tt.current, tt.previous)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func (suite *AnalyticsServiceTestSuite) TestCalculatePeriodComparison() {
	tests := []struct {
		name     string
		metrics  *Metrics
		expected PeriodComparison
	}{
		{
			name: "both previous periods exist",
			metrics: &Metrics{
				TotalVolume:       120,
				TotalEvents:       12,
				AverageEfficiency: 0.9,
				SamePeriodMinus1: &HistoricalMetrics{
					TotalVolume:       100,
					TotalEvents:       10,
					AverageEfficiency: 0.8,
				},
				SamePeriodMinus2: &HistoricalMetrics{
					TotalVolume:       110,
					TotalEvents:       11,
					AverageEfficiency: 0.85,
				},
			},
			expected: PeriodComparison{
				VsSamePeriodMinus1: ComparisonMetrics{
					VolumeChangePercent:     20,
					EventsChangePercent:     20,
					EfficiencyChangePercent: 12.5,
				},
				VsSamePeriodMinus2: ComparisonMetrics{
					VolumeChangePercent:     9.090909090909092,
					EventsChangePercent:     9.090909090909092,
					EfficiencyChangePercent: 5.88235294117647,
				},
			},
		},
		{
			name: "only same_period_-1 exists",
			metrics: &Metrics{
				TotalVolume:       120,
				TotalEvents:       12,
				AverageEfficiency: 0.9,
				SamePeriodMinus1: &HistoricalMetrics{
					TotalVolume:       100,
					TotalEvents:       10,
					AverageEfficiency: 0.8,
				},
				SamePeriodMinus2: nil,
			},
			expected: PeriodComparison{
				VsSamePeriodMinus1: ComparisonMetrics{
					VolumeChangePercent:     20,
					EventsChangePercent:     20,
					EfficiencyChangePercent: 12.5,
				},
				VsSamePeriodMinus2: ComparisonMetrics{
					VolumeChangePercent:     0,
					EventsChangePercent:     0,
					EfficiencyChangePercent: 0,
				},
			},
		},
		{
			name: "no previous periods exist",
			metrics: &Metrics{
				TotalVolume:       120,
				TotalEvents:       12,
				AverageEfficiency: 0.9,
				SamePeriodMinus1:  nil,
				SamePeriodMinus2:  nil,
			},
			expected: PeriodComparison{
				VsSamePeriodMinus1: ComparisonMetrics{
					VolumeChangePercent:     0,
					EventsChangePercent:     0,
					EfficiencyChangePercent: 0,
				},
				VsSamePeriodMinus2: ComparisonMetrics{
					VolumeChangePercent:     0,
					EventsChangePercent:     0,
					EfficiencyChangePercent: 0,
				},
			},
		},
		{
			name: "zero previous values",
			metrics: &Metrics{
				TotalVolume:       120,
				TotalEvents:       12,
				AverageEfficiency: 0.9,
				SamePeriodMinus1: &HistoricalMetrics{
					TotalVolume:       0,
					TotalEvents:       0,
					AverageEfficiency: 0,
				},
			},
			expected: PeriodComparison{
				VsSamePeriodMinus1: ComparisonMetrics{
					VolumeChangePercent:     100, // from 0 to 120
					EventsChangePercent:     100, // from 0 to 12
					EfficiencyChangePercent: 100, // from 0 to 0.9
				},
				VsSamePeriodMinus2: ComparisonMetrics{
					VolumeChangePercent:     0,
					EventsChangePercent:     0,
					EfficiencyChangePercent: 0,
				},
			},
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			result := CalculatePeriodComparison(tt.metrics)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus1.VolumeChangePercent, result.VsSamePeriodMinus1.VolumeChangePercent, 0.001)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus1.EventsChangePercent, result.VsSamePeriodMinus1.EventsChangePercent, 0.001)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus1.EfficiencyChangePercent, result.VsSamePeriodMinus1.EfficiencyChangePercent, 0.001)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus2.VolumeChangePercent, result.VsSamePeriodMinus2.VolumeChangePercent, 0.001)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus2.EventsChangePercent, result.VsSamePeriodMinus2.EventsChangePercent, 0.001)
			assert.InDelta(t, tt.expected.VsSamePeriodMinus2.EfficiencyChangePercent, result.VsSamePeriodMinus2.EfficiencyChangePercent, 0.001)
		})
	}
}

func TestAnalyticsServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyticsServiceTestSuite))
}
