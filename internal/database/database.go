package database

import (
	"aiApiCaller/internal/models"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectToDatabase(databaseUrl string) (*gorm.DB, error) {

	db, err := gorm.Open(postgres.Open(databaseUrl), &gorm.Config{TranslateError: true})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	return db, nil

}

func RunMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(&models.User{}, &models.AIRequest{})

	if err != nil {
		return err
	}
	return nil
}
