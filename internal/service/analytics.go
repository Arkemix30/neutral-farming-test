package service

import (
	"time"

	"github.com/Arkemix30/neutral-farming-test/internal/repository"
)

// IrrigationAnalyticsService defines the interface for irrigation analytics business logic
type IrrigationAnalyticsService interface {
	GetAnalytics(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) (*AnalyticsResponse, error)
	GetLatestDataDate() (*time.Time, error)
	FarmExists(farmID uint) (bool, error)
}

// AnalyticsResponse represents the complete analytics response
type AnalyticsResponse struct {
	FarmID          uint              `json:"farm_id"`
	Period          Period            `json:"period"`
	Aggregation     string            `json:"aggregation"`
	Metrics         Metrics           `json:"metrics"`
	TimeSeries      []TimeSeriesPoint `json:"time_series"`
	SectorBreakdown []SectorBreakdown `json:"sector_breakdown"`
}

// Period represents a date range
type Period struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// HistoricalMetrics represents raw metrics for historical periods (without comparisons)
type HistoricalMetrics struct {
	TotalVolume       float64         `json:"total_irrigation_volume_mm"`
	TotalEvents       int             `json:"total_irrigation_events"`
	AverageEfficiency float64         `json:"average_efficiency"`
	EfficiencyRange   EfficiencyRange `json:"efficiency_range"`
}

// Metrics represents aggregated metrics
type Metrics struct {
	TotalVolume       float64            `json:"total_irrigation_volume_mm"`
	TotalEvents       int                `json:"total_irrigation_events"`
	AverageEfficiency float64            `json:"average_efficiency"`
	EfficiencyRange   EfficiencyRange    `json:"efficiency_range"`
	SamePeriodMinus1  *HistoricalMetrics `json:"same_period_-1,omitempty"`
	SamePeriodMinus2  *HistoricalMetrics `json:"same_period_-2,omitempty"`
	PeriodComparison  PeriodComparison   `json:"period_comparison"`
}

// EfficiencyRange represents min/max efficiency values
type EfficiencyRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// PeriodComparison represents year-over-year percentage changes
type PeriodComparison struct {
	VsSamePeriodMinus1 ComparisonMetrics `json:"vs_same_period_-1"`
	VsSamePeriodMinus2 ComparisonMetrics `json:"vs_same_period_-2"`
}

// ComparisonMetrics represents percentage changes
type ComparisonMetrics struct {
	VolumeChangePercent     float64 `json:"volume_change_percent"`
	EventsChangePercent     float64 `json:"events_change_percent"`
	EfficiencyChangePercent float64 `json:"efficiency_change_percent"`
}

// TimeSeriesPoint represents a point in the time series
type TimeSeriesPoint struct {
	Date          time.Time `json:"date"`
	NominalAmount float64   `json:"nominal_amount_mm"`
	RealAmount    float64   `json:"real_amount_mm"`
	Efficiency    float64   `json:"efficiency"`
	EventCount    int       `json:"event_count"`
}

// SectorBreakdown represents sector-level metrics
type SectorBreakdown struct {
	SectorID          uint    `json:"sector_id"`
	SectorName        string  `json:"sector_name"`
	TotalVolume       float64 `json:"total_volume_mm"`
	AverageEfficiency float64 `json:"average_efficiency"`
}

// irrigationAnalyticsService implements IrrigationAnalyticsService
type irrigationAnalyticsService struct {
	repo repository.IrrigationAnalyticsRepository
}

// NewIrrigationAnalyticsService creates a new irrigation analytics service
func NewIrrigationAnalyticsService(repo repository.IrrigationAnalyticsRepository) IrrigationAnalyticsService {
	return &irrigationAnalyticsService{repo: repo}
}

// GetLatestDataDate retrieves the most recent start_time from the database
func (s *irrigationAnalyticsService) GetLatestDataDate() (*time.Time, error) {
	var latestDate time.Time
	err := s.repo.GetLatestDataDate(&latestDate)
	return &latestDate, err
}

// FarmExists checks if a farm with the given ID exists
func (s *irrigationAnalyticsService) FarmExists(farmID uint) (bool, error) {
	return s.repo.FarmExists(farmID)
}

// GetAnalytics retrieves complete analytics for the specified parameters
func (s *irrigationAnalyticsService) GetAnalytics(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) (*AnalyticsResponse, error) {
	response := &AnalyticsResponse{
		FarmID:      farmID,
		Period:      Period{Start: startDate, End: endDate},
		Aggregation: aggregation,
	}

	// Get time series data
	timeSeries, err := s.repo.GetTimeSeriesAggregations(farmID, startDate, endDate, sectorID, aggregation)
	if err != nil {
		return nil, err
	}

	// Convert to response format
	response.TimeSeries = make([]TimeSeriesPoint, len(timeSeries))
	for i, ts := range timeSeries {
		response.TimeSeries[i] = TimeSeriesPoint{
			Date:          ts.Date,
			NominalAmount: ts.NominalAmount,
			RealAmount:    ts.RealAmount,
			Efficiency:    ts.Efficiency,
			EventCount:    ts.EventCount,
		}
	}

	// Get total metrics
	totalMetrics, err := s.repo.GetTotalMetrics(farmID, startDate, endDate, sectorID)
	if err != nil {
		return nil, err
	}

	response.Metrics = Metrics{
		TotalVolume:       totalMetrics.TotalVolume,
		TotalEvents:       totalMetrics.TotalEvents,
		AverageEfficiency: totalMetrics.AverageEfficiency,
		EfficiencyRange: EfficiencyRange{
			Min: totalMetrics.EfficiencyMin,
			Max: totalMetrics.EfficiencyMax,
		},
	}

	// Get sector breakdown (only if no specific sector filter)
	if sectorID == nil {
		sectorData, err := s.repo.GetSectorBreakdown(farmID, startDate, endDate)
		if err != nil {
			return nil, err
		}

		response.SectorBreakdown = make([]SectorBreakdown, len(sectorData))
		for i, sd := range sectorData {
			response.SectorBreakdown[i] = SectorBreakdown{
				SectorID:          sd.SectorID,
				SectorName:        sd.SectorName,
				TotalVolume:       sd.TotalVolume,
				AverageEfficiency: sd.AverageEfficiency,
			}
		}
	}

	// Get year-over-year data
	yoyData, err := s.repo.GetYearOverYearData(farmID, startDate, endDate, sectorID)
	if err != nil {
		return nil, err
	}

	// Convert year-over-year data
	if yoyData.SamePeriodMinus1 != nil {
		response.Metrics.SamePeriodMinus1 = &HistoricalMetrics{
			TotalVolume:       yoyData.SamePeriodMinus1.TotalVolume,
			TotalEvents:       yoyData.SamePeriodMinus1.TotalEvents,
			AverageEfficiency: yoyData.SamePeriodMinus1.AverageEfficiency,
			EfficiencyRange: EfficiencyRange{
				Min: yoyData.SamePeriodMinus1.EfficiencyMin,
				Max: yoyData.SamePeriodMinus1.EfficiencyMax,
			},
		}
	}

	if yoyData.SamePeriodMinus2 != nil {
		response.Metrics.SamePeriodMinus2 = &HistoricalMetrics{
			TotalVolume:       yoyData.SamePeriodMinus2.TotalVolume,
			TotalEvents:       yoyData.SamePeriodMinus2.TotalEvents,
			AverageEfficiency: yoyData.SamePeriodMinus2.AverageEfficiency,
			EfficiencyRange: EfficiencyRange{
				Min: yoyData.SamePeriodMinus2.EfficiencyMin,
				Max: yoyData.SamePeriodMinus2.EfficiencyMax,
			},
		}
	}

	// Calculate period comparisons
	response.Metrics.PeriodComparison = CalculatePeriodComparison(&response.Metrics)

	return response, nil
}

// CalculatePeriodComparison calculates percentage changes between periods
func CalculatePeriodComparison(metrics *Metrics) PeriodComparison {
	comparison := PeriodComparison{}

	// Compare with same period -1
	if metrics.SamePeriodMinus1 != nil {
		comparison.VsSamePeriodMinus1 = ComparisonMetrics{
			VolumeChangePercent:     calculatePercentChange(metrics.TotalVolume, metrics.SamePeriodMinus1.TotalVolume),
			EventsChangePercent:     calculatePercentChange(float64(metrics.TotalEvents), float64(metrics.SamePeriodMinus1.TotalEvents)),
			EfficiencyChangePercent: calculatePercentChange(metrics.AverageEfficiency, metrics.SamePeriodMinus1.AverageEfficiency),
		}
	} else {
		comparison.VsSamePeriodMinus1 = ComparisonMetrics{
			VolumeChangePercent:     0,
			EventsChangePercent:     0,
			EfficiencyChangePercent: 0,
		}
	}

	// Compare with same period -2
	if metrics.SamePeriodMinus2 != nil {
		comparison.VsSamePeriodMinus2 = ComparisonMetrics{
			VolumeChangePercent:     calculatePercentChange(metrics.TotalVolume, metrics.SamePeriodMinus2.TotalVolume),
			EventsChangePercent:     calculatePercentChange(float64(metrics.TotalEvents), float64(metrics.SamePeriodMinus2.TotalEvents)),
			EfficiencyChangePercent: calculatePercentChange(metrics.AverageEfficiency, metrics.SamePeriodMinus2.AverageEfficiency),
		}
	} else {
		comparison.VsSamePeriodMinus2 = ComparisonMetrics{
			VolumeChangePercent:     0,
			EventsChangePercent:     0,
			EfficiencyChangePercent: 0,
		}
	}

	return comparison
}

// calculatePercentChange calculates ((current - previous) / previous) * 100 with division by zero protection
func calculatePercentChange(current, previous float64) float64 {
	if previous == 0 {
		if current == 0 {
			return 0 // Both zero, no change
		}
		return 100 // From zero to non-zero, infinite growth
	}
	return ((current - previous) / previous) * 100
}
