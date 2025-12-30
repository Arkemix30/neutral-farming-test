package model

import "time"

// Farm represents a farm entity
type Farm struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"not null"`
}

// IrrigationSector represents an irrigation sector within a farm
type IrrigationSector struct {
	ID     uint   `gorm:"primaryKey"`
	FarmID uint   `gorm:"not null;index"`
	Name   string `gorm:"not null"`
	Farm   Farm   `gorm:"foreignKey:FarmID"`
}

// IrrigationData represents irrigation data records
type IrrigationData struct {
	ID                 uint      `gorm:"primaryKey"`
	FarmID             uint      `gorm:"not null;index"`
	IrrigationSectorID uint      `gorm:"not null;index"`
	StartTime          time.Time `gorm:"not null;index"`
	EndTime            time.Time `gorm:"not null"`
	NominalAmount      float32   `gorm:"type:numeric(10,2);not null"` // in mm
	RealAmount         float32   `gorm:"type:numeric(10,2);not null"` // in mm
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Farm               Farm             `gorm:"foreignKey:FarmID"`
	IrrigationSector   IrrigationSector `gorm:"foreignKey:IrrigationSectorID"`
}
