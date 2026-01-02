package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/Arkemix30/neutral-farming-test/internal/model"
	"github.com/Arkemix30/neutral-farming-test/internal/service"
)

// MockAnalyticsService implements IrrigationAnalyticsService for testing
type MockAnalyticsService struct {
	getAnalyticsFunc      func(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) (*service.AnalyticsResponse, error)
	getLatestDataDateFunc func() (*time.Time, error)
	farmExistsFunc        func(farmID uint) (bool, error)
}

func (m *MockAnalyticsService) GetAnalytics(farmID uint, startDate, endDate time.Time, sectorID *uint, aggregation string) (*service.AnalyticsResponse, error) {
	if m.getAnalyticsFunc != nil {
		return m.getAnalyticsFunc(farmID, startDate, endDate, sectorID, aggregation)
	}
	return nil, nil
}

func (m *MockAnalyticsService) GetLatestDataDate() (*time.Time, error) {
	if m.getLatestDataDateFunc != nil {
		return m.getLatestDataDateFunc()
	}
	return nil, nil
}

func (m *MockAnalyticsService) FarmExists(farmID uint) (bool, error) {
	if m.farmExistsFunc != nil {
		return m.farmExistsFunc(farmID)
	}
	return true, nil
}

type AnalyticsControllerTestSuite struct {
	suite.Suite
	router      *gin.Engine
	mockService *MockAnalyticsService
	controller  *AnalyticsController
}

func (suite *AnalyticsControllerTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)
	suite.mockService = &MockAnalyticsService{}
	suite.controller = &AnalyticsController{service: suite.mockService}
	suite.router = gin.New()
	suite.router.GET("/v1/farms/:farm_id/irrigation/analytics", suite.controller.GetIrrigationAnalytics)

	// Set up default mock behaviors
	latestDate := time.Date(2023, 12, 15, 10, 30, 0, 0, time.UTC)
	suite.mockService.getLatestDataDateFunc = func() (*time.Time, error) {
		return &latestDate, nil
	}
	suite.mockService.farmExistsFunc = func(farmID uint) (bool, error) {
		return true, nil
	}
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsDefaultDates() {
	latestDate := time.Date(2023, 12, 15, 10, 30, 0, 0, time.UTC)
	suite.mockService.getLatestDataDateFunc = func() (*time.Time, error) {
		return &latestDate, nil
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics", nil)

	req, err := suite.controller.parseAndValidateQueryParams(c)

	assert.NoError(suite.T(), err)
	// Should default to last month of latest data
	expectedStart := time.Date(2023, 11, 15, 10, 30, 0, 0, time.UTC)
	expectedEnd := latestDate
	assert.Equal(suite.T(), expectedStart, req.StartDate)
	assert.Equal(suite.T(), expectedEnd, req.EndDate)
	assert.Nil(suite.T(), req.SectorID)
	assert.Equal(suite.T(), AggregationDaily, req.Aggregation)
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsWithDates() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z", nil)

	req, err := suite.controller.parseAndValidateQueryParams(c)

	assert.NoError(suite.T(), err)
	expectedStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	expectedEnd := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	assert.Equal(suite.T(), expectedStart, req.StartDate)
	assert.Equal(suite.T(), expectedEnd, req.EndDate)
	assert.Nil(suite.T(), req.SectorID)
	assert.Equal(suite.T(), AggregationDaily, req.Aggregation)
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsWithSectorAndAggregation() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?sector_id=5&aggregation=weekly", nil)

	req, err := suite.controller.parseAndValidateQueryParams(c)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), req.SectorID)
	assert.Equal(suite.T(), uint(5), *req.SectorID)
	assert.Equal(suite.T(), AggregationWeekly, req.Aggregation)
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsInvalidFarmID() {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/farms/abc/irrigation/analytics", nil)
	req.Header.Set("Content-Type", "application/json")

	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	var response model.AppError
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), response.Message, "farm_id must be a positive integer")
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsInvalidStartDate() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?start_date=invalid-date&end_date=2024-01-31T23:59:59Z", nil)

	_, err := suite.controller.parseAndValidateQueryParams(c)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "start_date must be in RFC3339 format")
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsInvalidEndDate() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?start_date=2024-01-01T00:00:00Z&end_date=invalid-date", nil)

	_, err := suite.controller.parseAndValidateQueryParams(c)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "end_date must be in RFC3339 format")
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsStartAfterEnd() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?start_date=2024-01-31T00:00:00Z&end_date=2024-01-01T00:00:00Z", nil)

	_, err := suite.controller.parseAndValidateQueryParams(c)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "start_date must be before or equal to end_date")
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsInvalidSectorID() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?sector_id=abc", nil)

	_, err := suite.controller.parseAndValidateQueryParams(c)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "sector_id must be a positive integer")
}

func (suite *AnalyticsControllerTestSuite) TestParseAndValidateQueryParamsInvalidAggregation() {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?aggregation=hourly", nil)

	_, err := suite.controller.parseAndValidateQueryParams(c)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "aggregation must be one of: daily, weekly, monthly")
}

func (suite *AnalyticsControllerTestSuite) TestGetIrrigationAnalyticsFarmNotFound() {
	suite.mockService.farmExistsFunc = func(farmID uint) (bool, error) {
		return false, nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/farms/999/irrigation/analytics", nil)
	req.Header.Set("Content-Type", "application/json")

	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
	var response model.AppError
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), response.Message, "Farm")
}

func (suite *AnalyticsControllerTestSuite) TestGetIrrigationAnalyticsSuccess() {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)

	mockResponse := &service.AnalyticsResponse{
		FarmID:      1,
		Period:      service.Period{Start: startDate, End: endDate},
		Aggregation: "daily",
		Metrics: service.Metrics{
			TotalVolume:       1000.0,
			TotalEvents:       50,
			AverageEfficiency: 0.85,
			EfficiencyRange: service.EfficiencyRange{
				Min: 0.7,
				Max: 0.95,
			},
		},
		TimeSeries: []service.TimeSeriesPoint{
			{
				Date:          startDate,
				NominalAmount: 50.0,
				RealAmount:    42.5,
				Efficiency:    0.85,
				EventCount:    5,
			},
		},
		SectorBreakdown: []service.SectorBreakdown{
			{
				SectorID:          1,
				SectorName:        "Sector A",
				TotalVolume:       500.0,
				AverageEfficiency: 0.88,
			},
		},
	}

	suite.mockService.getAnalyticsFunc = func(farmID uint, start, end time.Time, sectorID *uint, agg string) (*service.AnalyticsResponse, error) {
		return mockResponse, nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/v1/farms/1/irrigation/analytics?start_date=2024-01-01T00:00:00Z&end_date=2024-01-31T23:59:59Z", nil)
	req.Header.Set("Content-Type", "application/json")

	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	var response service.AnalyticsResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), uint(1), response.FarmID)
	assert.Equal(suite.T(), 1000.0, response.Metrics.TotalVolume)
	assert.Len(suite.T(), response.TimeSeries, 1)
	assert.Len(suite.T(), response.SectorBreakdown, 1)
}

func TestAnalyticsControllerTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyticsControllerTestSuite))
}
