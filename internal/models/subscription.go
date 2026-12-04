package models

import (
	"time"
	"uuid"
)

type Plan struct {
	ID             uint   `gorm:"primaryKey"`
	Code           string `gorm:"size:32;not null;uniqueIndex"`
	Name           string `gorm:"size:100;not null"`
	DurationDays   int    `gorm:"not null;default:0"`
	DurationMonths int    `gorm:"not null;default:0"`
}

type Status string

const (
	StatusActive   Status = "active"
	StatusCanceled Status = "canceled"
)

type Subscription struct {
	ID uint `gorm:"primaryKey"`

	// char(36) stores the UUID's string representation.
	UserID uuid.UUID `gorm:"type:char(36);not null;uniqueIndex"`

	PlanID uint `gorm:"not null;index"`
	Plan   Plan `gorm:"foreignKey:PlanID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	Status   Status    `gorm:"size:20;not null"`
	StartsAt time.Time `gorm:"not null"`
	EndsAt   time.Time `gorm:"not null;index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
