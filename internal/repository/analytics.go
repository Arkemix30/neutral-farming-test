package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/Arkemix30/neutral-farming-test/internal/model"
)

// IrrigationAnalyticsRepository defines the interface for irrigation analytics data access
type IrrigationAnalyticsRepository interface {
	GetTimeSeriesAggregations(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) ([]TimeSeriesAggregation, error)
	GetTotalMetrics(farmID uint, startDate, endDate time.Time, sectorID *uint) (*TotalMetrics, error)
	GetSectorBreakdown(farmID uint, startDate, endDate time.Time) ([]SectorBreakdown, error)
	GetYearOverYearData(farmID uint, currentStart, currentEnd time.Time, sectorID *uint) (*YearOverYearData, error)
	GetLatestDataDate(latestDate *time.Time) error
	FarmExists(farmID uint) (bool, error)
}

// TimeSeriesAggregation represents aggregated time series data
type TimeSeriesAggregation struct {
	Date          time.Time `json:"date"`
	NominalAmount float64   `json:"nominal_amount_mm"`
	RealAmount    float64   `json:"real_amount_mm"`
	Efficiency    float64   `json:"efficiency"`
	EventCount    int       `json:"event_count"`
}

// TotalMetrics represents total aggregated metrics
type TotalMetrics struct {
	TotalVolume       float64 `json:"total_irrigation_volume_mm"`
	TotalEvents       int     `json:"total_irrigation_events"`
	AverageEfficiency float64 `json:"average_efficiency"`
	EfficiencyMin     float64 `json:"efficiency_min"`
	EfficiencyMax     float64 `json:"efficiency_max"`
}

// SectorBreakdown represents metrics broken down by sector
type SectorBreakdown struct {
	SectorID          uint    `json:"sector_id"`
	SectorName        string  `json:"sector_name"`
	TotalVolume       float64 `json:"total_volume_mm"`
	AverageEfficiency float64 `json:"average_efficiency"`
	EventCount        int     `json:"event_count"`
}

// YearOverYearData represents year-over-year comparison data
type YearOverYearData struct {
	SamePeriodMinus1 *TotalMetrics `json:"same_period_-1,omitempty"`
	SamePeriodMinus2 *TotalMetrics `json:"same_period_-2,omitempty"`
}

// irrigationAnalyticsRepository implements IrrigationAnalyticsRepository
type irrigationAnalyticsRepository struct {
	db *gorm.DB
}

// NewIrrigationAnalyticsRepository creates a new irrigation analytics repository
func NewIrrigationAnalyticsRepository(db *gorm.DB) IrrigationAnalyticsRepository {
	return &irrigationAnalyticsRepository{db: db}
}

// GetTimeSeriesAggregations retrieves time-series aggregated data
func (r *irrigationAnalyticsRepository) GetTimeSeriesAggregations(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) ([]TimeSeriesAggregation, error) {
	var results []TimeSeriesAggregation

	query := r.db.Model(&model.IrrigationData{}).
		Select(getTimeSeriesSelect(aggregation)).
		Where("farm_id = ? AND start_time >= ? AND start_time <= ?", farmID, startDate, endDate)

	if sectorID != nil {
		query = query.Where("irrigation_sector_id = ?", *sectorID)
	}

	err := query.Group(getTimeSeriesGroupBy(aggregation)).
		Order("date_bucket").
		Scan(&results).Error

	return results, err
}

// GetTotalMetrics retrieves total aggregated metrics for the period
func (r *irrigationAnalyticsRepository) GetTotalMetrics(farmID uint, startDate, endDate time.Time, sectorID *uint) (*TotalMetrics, error) {
	var result struct {
		TotalVolume       float64
		TotalEvents       int
		AverageEfficiency float64
		EfficiencyMin     float64
		EfficiencyMax     float64
	}

	query := r.db.Model(&model.IrrigationData{}).
		Select(`
			COALESCE(SUM(real_amount), 0) as total_volume,
			COUNT(*) as total_events,
			COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as average_efficiency,
			COALESCE(MIN(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency_min,
			COALESCE(MAX(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency_max
		`).
		Where("farm_id = ? AND start_time >= ? AND start_time <= ?", farmID, startDate, endDate)

	if sectorID != nil {
		query = query.Where("irrigation_sector_id = ?", *sectorID)
	}

	err := query.Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &TotalMetrics{
		TotalVolume:       result.TotalVolume,
		TotalEvents:       result.TotalEvents,
		AverageEfficiency: result.AverageEfficiency,
		EfficiencyMin:     result.EfficiencyMin,
		EfficiencyMax:     result.EfficiencyMax,
	}, nil
}

// GetSectorBreakdown retrieves metrics broken down by irrigation sector
func (r *irrigationAnalyticsRepository) GetSectorBreakdown(farmID uint, startDate, endDate time.Time) ([]SectorBreakdown, error) {
	var results []SectorBreakdown

	err := r.db.Model(&model.IrrigationData{}).
		Select(`
			irrigation_sector_id as sector_id,
			COALESCE(sector.name, 'Unknown') as sector_name,
			COALESCE(SUM(real_amount), 0) as total_volume,
			COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as average_efficiency,
			COUNT(*) as event_count
		`).
		Joins("LEFT JOIN irrigation_sectors sector ON irrigation_data.irrigation_sector_id = sector.id").
		Where("irrigation_data.farm_id = ? AND start_time >= ? AND start_time <= ?", farmID, startDate, endDate).
		Group("irrigation_sector_id, sector.name").
		Order("sector.name").
		Scan(&results).Error

	return results, err
}

// GetYearOverYearData retrieves year-over-year comparison data
func (r *irrigationAnalyticsRepository) GetYearOverYearData(farmID uint, currentStart, currentEnd time.Time, sectorID *uint) (*YearOverYearData, error) {
	data := &YearOverYearData{}

	// Calculate same period -1
	period1Start := currentStart.AddDate(-1, 0, 0)
	period1End := currentEnd.AddDate(-1, 0, 0)

	// Handle leap year: if original end date was Feb 29, adjust previous year to Feb 28
	if currentEnd.Month() == 2 && currentEnd.Day() == 29 {
		period1End = time.Date(period1Start.Year(), 2, 28, 23, 59, 59, 0, time.UTC)
	}

	metrics1, err := r.GetTotalMetrics(farmID, period1Start, period1End, sectorID)
	if err == nil && metrics1.TotalEvents > 0 {
		data.SamePeriodMinus1 = metrics1
	}

	// Calculate same period -2
	period2Start := currentStart.AddDate(-2, 0, 0)
	period2End := currentEnd.AddDate(-2, 0, 0)

	// Handle leap year for period -2 as well
	if currentEnd.Month() == 2 && currentEnd.Day() == 29 {
		period2End = time.Date(period2Start.Year(), 2, 28, 23, 59, 59, 0, time.UTC)
	}

	metrics2, err := r.GetTotalMetrics(farmID, period2Start, period2End, sectorID)
	if err == nil && metrics2.TotalEvents > 0 {
		data.SamePeriodMinus2 = metrics2
	}

	return data, nil
}

// getTimeSeriesSelect returns the SELECT clause for time series aggregation
func getTimeSeriesSelect(aggregation string) string {
	dateTrunc := getDateTruncFunction(aggregation)
	return `
		` + dateTrunc + ` as date_bucket,
		COALESCE(SUM(real_amount), 0) as nominal_amount,
		COALESCE(SUM(real_amount), 0) as real_amount,
		COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency,
		COUNT(*) as event_count
	`
}

// getTimeSeriesGroupBy returns the GROUP BY clause for time series aggregation
func getTimeSeriesGroupBy(aggregation string) string {
	return getDateTruncFunction(aggregation)
}

// GetLatestDataDate retrieves the most recent start_time from the database
func (r *irrigationAnalyticsRepository) GetLatestDataDate(latestDate *time.Time) error {
	return r.db.Model(&model.IrrigationData{}).
		Select("MAX(start_time) as latest_date").
		Scan(latestDate).Error
}

// FarmExists checks if a farm with the given ID exists
func (r *irrigationAnalyticsRepository) FarmExists(farmID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Farm{}).Where("id = ?", farmID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// getDateTruncFunction returns the appropriate date_trunc function call
func getDateTruncFunction(aggregation string) string {
	switch aggregation {
	case "weekly":
		return "date_trunc('week', start_time)"
	case "monthly":
		return "date_trunc('month', start_time)"
	default: // daily
		return "date_trunc('day', start_time)"
	}
}
