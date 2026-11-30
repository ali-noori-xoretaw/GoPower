package db

import (
	"GoPower/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		dsn = "file::memory:?cache=shared"
	}

	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	err = database.AutoMigrate(
		&models.PowerStation{},
		&models.ConsumerMeter{},
	)
	if err != nil {
		return nil, err
	}

	return database, nil
}
