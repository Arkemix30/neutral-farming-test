package main

import (
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/Arkemix30/neutral-farming-test/internal/model"
)

// SeedData holds the generated seed data
type SeedData struct {
	Farms   []model.Farm
	Sectors []model.IrrigationSector
	Records []model.IrrigationData
}

// getEnvInt gets an environment variable as int or returns default
func getEnvInt(key string, defaultVal int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func main() {
	log.Println("Starting data seeding...")

	// Load environment
	_ = godotenv.Load()

	// Get configuration
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:peterpan@localhost:5432/neutrallocal?sslmode=disable"
		log.Printf("Using default database URL: %s", databaseURL)
	}

	recordsCount := getEnvInt("SEED_RECORDS_COUNT", 1500)
	startYear := getEnvInt("SEED_START_YEAR", 2021)
	endYear := getEnvInt("SEED_END_YEAR", 2023)

	log.Printf("Seeding %d records from %d to %d", recordsCount, startYear, endYear)

	// Initialize database
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate
	if err := db.AutoMigrate(&model.Farm{}, &model.IrrigationSector{}, &model.IrrigationData{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Generate seed data
	seedData := generateSeedData(recordsCount, startYear, endYear)

	// Insert data idempotently
	if err := insertSeedData(db, seedData); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	log.Println("Data seeding completed successfully!")
}

// generateSeedData creates realistic test data with anomalies
func generateSeedData(recordsCount, startYear, endYear int) *SeedData {
	seedData := &SeedData{}

	// Create farms
	farms := []model.Farm{
		{Name: "Green Valley Farm"},
		{Name: "Sunny Acres Farm"},
	}
	seedData.Farms = farms

	// Create sectors for each farm
	sectorNames := []string{"North Field", "South Field", "East Field"}
	for _, farm := range farms {
		for _, sectorName := range sectorNames {
			seedData.Sectors = append(seedData.Sectors, model.IrrigationSector{
				FarmID: farm.ID, // Will be set after insertion
				Name:   sectorName,
			})
		}
	}

	// Generate irrigation records
	rand.Seed(time.Now().UnixNano())
	startDate := time.Date(startYear, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(endYear, 12, 31, 23, 59, 59, 0, time.UTC)

	totalSectors := len(seedData.Sectors)
	recordsPerSector := recordsCount / totalSectors
	if recordsPerSector == 0 {
		recordsPerSector = 1
	}

	for sectorIdx := 0; sectorIdx < totalSectors; sectorIdx++ {
		sectorRecords := recordsPerSector
		if sectorIdx == totalSectors-1 {
			// Last sector gets remaining records
			sectorRecords = recordsCount - (sectorIdx * recordsPerSector)
		}

		for i := 0; i < sectorRecords; i++ {
			record := generateIrrigationRecord(startDate, endDate, uint(sectorIdx+1))

			// Add anomalies (5-10% of records)
			if rand.Float32() < 0.08 {
				record = addAnomaly(record)
			}

			seedData.Records = append(seedData.Records, record)
		}
	}

	return seedData
}

// generateIrrigationRecord creates a realistic irrigation record
func generateIrrigationRecord(startDate, endDate time.Time, sectorID uint) model.IrrigationData {
	// Random date within range
	daysDiff := int(endDate.Sub(startDate).Hours() / 24)
	randomDays := rand.Intn(daysDiff)
	randomDate := startDate.AddDate(0, 0, randomDays)

	// Seasonal variation for nominal amount (higher in summer)
	month := randomDate.Month()
	var baseNominal float32
	switch {
	case month >= 6 && month <= 8: // Summer
		baseNominal = 30 + rand.Float32()*20 // 30-50mm
	case month >= 3 && month <= 5 || month >= 9 && month <= 11: // Spring/Fall
		baseNominal = 15 + rand.Float32()*15 // 15-30mm
	default: // Winter
		baseNominal = 10 + rand.Float32()*10 // 10-20mm
	}

	nominalAmount := baseNominal + rand.Float32()*5 - 2.5 // Add some variation

	// Efficiency with slight degradation over time
	yearsSinceStart := randomDate.Year() - startDate.Year()
	efficiencyDegradation := float32(yearsSinceStart) * 0.02                   // 2% per year
	baseEfficiency := 0.85 - efficiencyDegradation + rand.Float32()*0.1 - 0.05 // 0.7-0.95 range

	realAmount := nominalAmount * baseEfficiency

	// Random duration 1-4 hours
	durationHours := 1 + rand.Intn(4)
	startTime := randomDate.Add(time.Duration(rand.Intn(24)) * time.Hour)
	endTime := startTime.Add(time.Duration(durationHours) * time.Hour)

	return model.IrrigationData{
		FarmID:             (sectorID-1)/3 + 1, // Calculate farm ID from sector ID
		IrrigationSectorID: sectorID,
		StartTime:          startTime,
		EndTime:            endTime,
		NominalAmount:      nominalAmount,
		RealAmount:         realAmount,
	}
}

// addAnomaly introduces edge cases for testing error handling
func addAnomaly(record model.IrrigationData) model.IrrigationData {
	anomalyType := rand.Intn(4)

	switch anomalyType {
	case 0: // Zero nominal amount (division by zero in efficiency calc)
		record.NominalAmount = 0
		record.RealAmount = 0
	case 1: // Extreme efficiency (near 0)
		record.RealAmount = record.NominalAmount * 0.05 // 5% efficiency
	case 2: // Extreme efficiency (near 1)
		record.RealAmount = record.NominalAmount * 0.99 // 99% efficiency
	case 3: // Negative real amount (shouldn't happen but test robustness)
		record.RealAmount = -record.NominalAmount * 0.1
	}

	return record
}

// insertSeedData inserts data idempotently
func insertSeedData(db *gorm.DB, seedData *SeedData) error {
	// Insert farms (idempotent)
	for i := range seedData.Farms {
		farm := &seedData.Farms[i]
		result := db.FirstOrCreate(farm, model.Farm{Name: farm.Name})
		if result.Error != nil {
			return result.Error
		}
		log.Printf("Farm created/found: %s (ID: %d)", farm.Name, farm.ID)

		// Update sector FarmIDs now that we have farm IDs
		for j := range seedData.Sectors {
			if j/3 == i { // 3 sectors per farm
				seedData.Sectors[j].FarmID = farm.ID
			}
		}
	}

	// Insert sectors (idempotent)
	for i := range seedData.Sectors {
		sector := &seedData.Sectors[i]
		result := db.FirstOrCreate(sector, model.IrrigationSector{
			FarmID: sector.FarmID,
			Name:   sector.Name,
		})
		if result.Error != nil {
			return result.Error
		}
		log.Printf("Sector created/found: %s (ID: %d)", sector.Name, sector.ID)

		// Update record IrrigationSectorIDs
		for j := range seedData.Records {
			if seedData.Records[j].IrrigationSectorID == uint(i+1) {
				seedData.Records[j].IrrigationSectorID = sector.ID
			}
		}
	}

	// Insert records in batches (not idempotent - will create duplicates if run multiple times)
	// For simplicity, we'll assume seeding is run once or data is cleared before re-seeding
	batchSize := 100
	totalRecords := len(seedData.Records)

	for i := 0; i < totalRecords; i += batchSize {
		end := i + batchSize
		if end > totalRecords {
			end = totalRecords
		}

		batch := seedData.Records[i:end]
		if err := db.CreateInBatches(batch, batchSize).Error; err != nil {
			return err
		}

		log.Printf("Inserted %d records (batch %d/%d)", len(batch), (i/batchSize)+1, (totalRecords+batchSize-1)/batchSize)
	}

	// Validation
	var farmCount, sectorCount, recordCount int64
	db.Model(&model.Farm{}).Count(&farmCount)
	db.Model(&model.IrrigationSector{}).Count(&sectorCount)
	db.Model(&model.IrrigationData{}).Count(&recordCount)

	log.Printf("Validation: %d farms, %d sectors, %d records", farmCount, sectorCount, recordCount)

	return nil
}
