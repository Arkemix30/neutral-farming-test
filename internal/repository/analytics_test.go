package repository

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type AnalyticsRepositoryTestSuite struct {
	suite.Suite
	mock sqlmock.Sqlmock
	db   *gorm.DB
	repo IrrigationAnalyticsRepository
}

func (suite *AnalyticsRepositoryTestSuite) SetupTest() {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(suite.T(), err)
	suite.mock = mock

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(suite.T(), err)
	suite.db = db

	suite.repo = NewIrrigationAnalyticsRepository(db)
}

func (suite *AnalyticsRepositoryTestSuite) TearDownTest() {
	sqlDB, _ := suite.db.DB()
	sqlDB.Close()
}

func (suite *AnalyticsRepositoryTestSuite) TestGetDateTruncFunction() {
	tests := []struct {
		name        string
		aggregation string
		expected    string
	}{
		{"daily", "daily", "date_trunc('day', start_time)"},
		{"weekly", "weekly", "date_trunc('week', start_time)"},
		{"monthly", "monthly", "date_trunc('month', start_time)"},
		{"default to daily", "invalid", "date_trunc('day', start_time)"},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			result := getDateTruncFunction(tt.aggregation)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func (suite *AnalyticsRepositoryTestSuite) TestGetTimeSeriesAggregations() {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	farmID := uint(1)
	aggregation := "daily"

	suite.mock.ExpectQuery(`.*`).
		WillReturnRows(sqlmock.NewRows([]string{"date_bucket", "nominal_amount", "real_amount", "efficiency", "event_count"}).
			AddRow(startDate, 100.0, 90.0, 0.9, 5))

	result, err := suite.repo.GetTimeSeriesAggregations(farmID, startDate, endDate, nil, aggregation)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 1)
	assert.Equal(suite.T(), 100.0, result[0].NominalAmount)
	assert.Equal(suite.T(), 90.0, result[0].RealAmount)
	assert.Equal(suite.T(), 0.9, result[0].Efficiency)
	assert.Equal(suite.T(), 5, result[0].EventCount)
}

func (suite *AnalyticsRepositoryTestSuite) TestGetTimeSeriesAggregationsWithSectorFilter() {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	farmID := uint(1)
	sectorID := uint(5)
	aggregation := "daily"

	expectedQuery := regexp.QuoteMeta(`
		date_trunc('day', start_time) as date_bucket,
		COALESCE(SUM(real_amount), 0) as nominal_amount,
		COALESCE(SUM(real_amount), 0) as real_amount,
		COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency,
		COUNT(*) as event_count
	`)

	suite.mock.ExpectQuery(expectedQuery).
		WithArgs(farmID, startDate, endDate, sectorID).
		WillReturnRows(sqlmock.NewRows([]string{"date_bucket", "nominal_amount", "real_amount", "efficiency", "event_count"}).
			AddRow(startDate, 50.0, 45.0, 0.9, 3))

	result, err := suite.repo.GetTimeSeriesAggregations(farmID, startDate, endDate, &sectorID, aggregation)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result, 1)
	assert.Equal(suite.T(), 50.0, result[0].NominalAmount)
	assert.Equal(suite.T(), 45.0, result[0].RealAmount)
}

func (suite *AnalyticsRepositoryTestSuite) TestGetTotalMetrics() {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	farmID := uint(1)

	expectedQuery := regexp.QuoteMeta(`
			COALESCE(SUM(real_amount), 0) as total_volume,
			COUNT(*) as total_events,
			COALESCE(AVG(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as average_efficiency,
			COALESCE(MIN(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency_min,
			COALESCE(MAX(CASE WHEN nominal_amount > 0 THEN real_amount / nominal_amount ELSE NULL END), 0) as efficiency_max
		`)

	suite.mock.ExpectQuery(expectedQuery).
		WithArgs(farmID, startDate, endDate).
		WillReturnRows(sqlmock.NewRows([]string{"total_volume", "total_events", "average_efficiency", "efficiency_min", "efficiency_max"}).
			AddRow(1000.0, 50, 0.85, 0.7, 0.95))

	result, err := suite.repo.GetTotalMetrics(farmID, startDate, endDate, nil)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), 1000.0, result.TotalVolume)
	assert.Equal(suite.T(), 50, result.TotalEvents)
	assert.Equal(suite.T(), 0.85, result.AverageEfficiency)
	assert.Equal(suite.T(), 0.7, result.EfficiencyMin)
	assert.Equal(suite.T(), 0.95, result.EfficiencyMax)
}

func (suite *AnalyticsRepositoryTestSuite) TestGetYearOverYearDataLeapYear() {
	// Test leap year handling: Feb 29, 2024 -> Feb 28, 2023
	currentStart := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	currentEnd := time.Date(2024, 2, 29, 23, 59, 59, 0, time.UTC) // Feb 29, 2024
	farmID := uint(1)

	// Expected period -1: Feb 1-28, 2023 (leap year adjustment)
	period1Start := time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC)
	period1End := time.Date(2023, 2, 28, 23, 59, 59, 0, time.UTC) // Adjusted to Feb 28

	// Mock the GetTotalMetrics calls
	suite.mock.ExpectQuery(`COALESCE\(SUM\(real_amount\), 0\) as total_volume.*`).
		WithArgs(farmID, period1Start, period1End).
		WillReturnRows(sqlmock.NewRows([]string{"total_volume", "total_events", "average_efficiency", "efficiency_min", "efficiency_max"}).
			AddRow(900.0, 45, 0.82, 0.65, 0.92))

	period2Start := time.Date(2022, 2, 1, 0, 0, 0, 0, time.UTC)
	period2End := time.Date(2022, 2, 28, 23, 59, 59, 0, time.UTC)

	suite.mock.ExpectQuery(`COALESCE\(SUM\(real_amount\), 0\) as total_volume.*`).
		WithArgs(farmID, period2Start, period2End).
		WillReturnRows(sqlmock.NewRows([]string{"total_volume", "total_events", "average_efficiency", "efficiency_min", "efficiency_max"}).
			AddRow(850.0, 42, 0.80, 0.62, 0.90))

	result, err := suite.repo.GetYearOverYearData(farmID, currentStart, currentEnd, nil)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result.SamePeriodMinus1)
	assert.Equal(suite.T(), 900.0, result.SamePeriodMinus1.TotalVolume)
	assert.Equal(suite.T(), 45, result.SamePeriodMinus1.TotalEvents)
	assert.NotNil(suite.T(), result.SamePeriodMinus2)
	assert.Equal(suite.T(), 850.0, result.SamePeriodMinus2.TotalVolume)
}

func (suite *AnalyticsRepositoryTestSuite) TestGetYearOverYearDataNoPreviousData() {
	currentStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	currentEnd := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	farmID := uint(1)

	// Mock calls that return no data (0 events)
	suite.mock.ExpectQuery(`COALESCE\(SUM\(real_amount\), 0\) as total_volume.*`).
		WithArgs(farmID, time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2023, 1, 31, 23, 59, 59, 0, time.UTC)).
		WillReturnRows(sqlmock.NewRows([]string{"total_volume", "total_events", "average_efficiency", "efficiency_min", "efficiency_max"}).
			AddRow(0.0, 0, 0.0, 0.0, 0.0))

	suite.mock.ExpectQuery(`COALESCE\(SUM\(real_amount\), 0\) as total_volume.*`).
		WithArgs(farmID, time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2022, 1, 31, 23, 59, 59, 0, time.UTC)).
		WillReturnRows(sqlmock.NewRows([]string{"total_volume", "total_events", "average_efficiency", "efficiency_min", "efficiency_max"}).
			AddRow(0.0, 0, 0.0, 0.0, 0.0))

	result, err := suite.repo.GetYearOverYearData(farmID, currentStart, currentEnd, nil)

	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), result.SamePeriodMinus1)
	assert.Nil(suite.T(), result.SamePeriodMinus2)
}

func (suite *AnalyticsRepositoryTestSuite) TestFarmExists() {
	farmID := uint(1)

	suite.mock.ExpectQuery(`SELECT count\(\*\) FROM "farms" WHERE id = \$1.*`).
		WithArgs(farmID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	exists, err := suite.repo.FarmExists(farmID)

	assert.NoError(suite.T(), err)
	assert.True(suite.T(), exists)
}

func (suite *AnalyticsRepositoryTestSuite) TestFarmExistsNotFound() {
	farmID := uint(999)

	suite.mock.ExpectQuery(`SELECT count\(\*\) FROM "farms" WHERE id = \$1.*`).
		WithArgs(farmID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	exists, err := suite.repo.FarmExists(farmID)

	assert.NoError(suite.T(), err)
	assert.False(suite.T(), exists)
}

func TestAnalyticsRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyticsRepositoryTestSuite))
}
