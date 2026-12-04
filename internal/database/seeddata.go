package database

import (
	"aiApiCaller/internal/models"
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedPlans(ctx context.Context, db *gorm.DB) error {
	plans := []models.Plan{
		{
			Code:         "30_days",
			Name:         "30 days",
			DurationDays: 30,
		},
		{
			Code:         "120_days",
			Name:         "120 days",
			DurationDays: 120,
		},
		{
			Code:           "yearly",
			Name:           "One year",
			DurationMonths: 12,
		},
	}

	err := db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"name",
				"duration_days",
				"duration_months",
			}),
		}).
		Create(&plans).Error
	if err != nil {
		return fmt.Errorf("seed plans: %w", err)
	}

	return nil
}

/*

tx := context.Background()

// Create or update tables and indexes.
if err := db.AutoMigrate(&subscription.Plan{}, &subscription.Subscription{}); err != nil {
	log.Fatal("migrate database:", err)
}

// Insert or update the initial plans.
if err := database.SeedPlans(ctx, db); err != nil {
	log.Fatal("seed plans:", err)
}



*/
