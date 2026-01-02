package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/steinfletcher/apitest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Arkemix30/neutral-farming-test/internal/controller"
	"github.com/Arkemix30/neutral-farming-test/internal/model"
)

type IntegrationTestSuite struct {
	suite.Suite
	db         *gorm.DB
	app        *gin.Engine
	testServer *httptest.Server
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Load test environment
	if err := godotenv.Load("../../.env"); err != nil {
		suite.T().Logf("Warning: .env file not found, using environment variables")
	}

	// Connect to test database
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:peterpan@localhost:5432/neutrallocal_test?sslmode=disable"
	}

	var err error
	suite.db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	assert.NoError(suite.T(), err)

	// Run migrations
	err = suite.db.AutoMigrate(&model.Farm{}, &model.IrrigationSector{}, &model.IrrigationData{})
	assert.NoError(suite.T(), err)

	// Seed test data
	suite.seedTestData()

	// Setup application
	ctrl := controller.NewAnalyticsController(suite.db)
	suite.app = gin.New()
	suite.app.GET("/v1/farms/:farm_id/irrigation/analytics", ctrl.GetIrrigationAnalytics)

	// Create test server
	suite.testServer = httptest.NewServer(suite.app)
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.testServer != nil {
		suite.testServer.Close()
	}
	sqlDB, _ := suite.db.DB()
	sqlDB.Close()
}

func (suite *IntegrationTestSuite) seedTestData() {
	// Clear existing data
	suite.db.Exec("DELETE FROM irrigation_data")
	suite.db.Exec("DELETE FROM irrigation_sectors")
	suite.db.Exec("DELETE FROM farms")

	// Create test farm
	farm := model.Farm{ID: 1, Name: "Test Farm"}
	suite.db.Create(&farm)

	// Create test sectors
	sectors := []model.IrrigationSector{
		{ID: 1, FarmID: 1, Name: "Sector A"},
		{ID: 2, FarmID: 1, Name: "Sector B"},
	}
	for _, sector := range sectors {
		suite.db.Create(&sector)
	}

	// Seed irrigation data for 2021-2023 (similar to production seeding)
	records := 0

	for year := 2021; year <= 2023; year++ {
		for month := 1; month <= 12; month++ {
			daysInMonth := 31
			if month == 2 {
				if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
					daysInMonth = 29 // Leap year
				} else {
					daysInMonth = 28
				}
			} else if month == 4 || month == 6 || month == 9 || month == 11 {
				daysInMonth = 30
			}

			for day := 1; day <= daysInMonth; day++ {
				// Create 2-3 records per day per sector
				for sectorID := 1; sectorID <= 2; sectorID++ {
					numRecords := 2 + (records % 2) // Alternate between 2 and 3

					for i := 0; i < numRecords; i++ {
						startTime := time.Date(year, time.Month(month), day, 6+i*4, 0, 0, 0, time.UTC)
						endTime := startTime.Add(time.Hour * 2)

						// Vary nominal and real amounts with some efficiency variation
						nominalBase := 100.0 + float32(records%50)
						realBase := nominalBase * (0.7 + float32(records%30)/100.0) // 70-99% efficiency

						data := model.IrrigationData{
							FarmID:             1,
							IrrigationSectorID: uint(sectorID),
							StartTime:          startTime,
							EndTime:            endTime,
							NominalAmount:      nominalBase,
							RealAmount:         realBase,
						}

						suite.db.Create(&data)
						records++
					}
				}
			}
		}
	}

	suite.T().Logf("Seeded %d test records", records)
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointHappyPath() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2023-01-01T00:00:00Z").
		Query("end_date", "2023-01-31T23:59:59Z").
		Query("aggregation", "daily").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			// Verify response structure
			assert.Equal(suite.T(), float64(1), response["farm_id"])
			assert.Equal(suite.T(), "daily", response["aggregation"])

			// Verify period
			period := response["period"].(map[string]interface{})
			assert.NotNil(suite.T(), period["start"])
			assert.NotNil(suite.T(), period["end"])

			// Verify metrics
			metrics := response["metrics"].(map[string]interface{})
			assert.Contains(suite.T(), metrics, "total_irrigation_volume_mm")
			assert.Contains(suite.T(), metrics, "total_irrigation_events")
			assert.Contains(suite.T(), metrics, "average_efficiency")
			assert.Contains(suite.T(), metrics, "efficiency_range")

			// Verify time series data exists
			timeSeries := response["time_series"].([]interface{})
			assert.Greater(suite.T(), len(timeSeries), 0)

			// Verify sector breakdown exists
			sectorBreakdown := response["sector_breakdown"].([]interface{})
			assert.Greater(suite.T(), len(sectorBreakdown), 0)

			return nil
		}).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointWithSectorFilter() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2023-01-01T00:00:00Z").
		Query("end_date", "2023-01-31T23:59:59Z").
		Query("sector_id", "1").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			// When sector filter is applied, sector_breakdown should be empty
			sectorBreakdown := response["sector_breakdown"].([]interface{})
			assert.Len(suite.T(), sectorBreakdown, 0)

			return nil
		}).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointYearOverYearComparisons() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2023-01-01T00:00:00Z").
		Query("end_date", "2023-01-31T23:59:59Z").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			metrics := response["metrics"].(map[string]interface{})

			// Should have year-over-year comparison data
			assert.Contains(suite.T(), metrics, "same_period_-1")
			assert.Contains(suite.T(), metrics, "same_period_-2")
			assert.Contains(suite.T(), metrics, "period_comparison")

			periodComparison := metrics["period_comparison"].(map[string]interface{})
			assert.Contains(suite.T(), periodComparison, "vs_same_period_-1")
			assert.Contains(suite.T(), periodComparison, "vs_same_period_-2")

			return nil
		}).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointWeeklyAggregation() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2023-01-01T00:00:00Z").
		Query("end_date", "2023-01-31T23:59:59Z").
		Query("aggregation", "weekly").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			assert.Equal(suite.T(), "weekly", response["aggregation"])

			timeSeries := response["time_series"].([]interface{})
			assert.Greater(suite.T(), len(timeSeries), 0)

			return nil
		}).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointInvalidFarmID() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/abc/irrigation/analytics").
		Expect(suite.T()).
		Status(http.StatusBadRequest).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointFarmNotFound() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/999/irrigation/analytics").
		Expect(suite.T()).
		Status(http.StatusNotFound).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointInvalidDateRange() {
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2023-01-31T00:00:00Z").
		Query("end_date", "2023-01-01T00:00:00Z").
		Expect(suite.T()).
		Status(http.StatusBadRequest).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointDefaultDateRange() {
	// Test without date parameters - should use defaults
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			// Should have data for the default period (last month of available data)
			timeSeries := response["time_series"].([]interface{})
			assert.Greater(suite.T(), len(timeSeries), 0)

			return nil
		}).
		End()
}

func (suite *IntegrationTestSuite) TestAnalyticsEndpointLeapYearHandling() {
	// Test Feb 29 leap year date range
	apitest.New().
		Handler(suite.app).
		Get("/v1/farms/1/irrigation/analytics").
		Query("start_date", "2024-02-01T00:00:00Z").
		Query("end_date", "2024-02-29T23:59:59Z").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, req *http.Request) error {
			var response map[string]interface{}
			err := json.NewDecoder(res.Body).Decode(&response)
			assert.NoError(suite.T(), err)

			// Should handle leap year correctly in year-over-year comparisons
			metrics := response["metrics"].(map[string]interface{})
			periodComparison := metrics["period_comparison"].(map[string]interface{})
			assert.Contains(suite.T(), periodComparison, "vs_same_period_-1")

			return nil
		}).
		End()
}

func TestIntegrationTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite.Run(t, new(IntegrationTestSuite))
}
