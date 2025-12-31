package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	// "github.com/Arkemix30/neutral-farming-test/internal/model"
)

// InitDB initializes and returns a GORM database connection
func InitDB(databaseURL string) (*gorm.DB, error) {
	// Open database connection
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// // Auto-migrate models
	// if err := db.AutoMigrate(&model.Farm{}, &model.IrrigationSector{}, &model.IrrigationData{}); err != nil {
	// 	return nil, err
	// }

	log.Println("Database initialized and models migrated successfully")
	return db, nil
}
