package models

import (
	"time"
	"uuid"
)

type AIRequestStatus string

const (
	AIRequestPending AIRequestStatus = "pending"
	AIRequestSuccess AIRequestStatus = "success"
	AIRequestFailed  AIRequestStatus = "failed"
)

type AIRequest struct {
	ID uint `gorm:"primaryKey"`

	UserID uuid.UUID `gorm:"type:char(36);not null;uniqueIndex:idx_ai_user_key"`

	IdempotencyKey string `gorm:"size:128;not null;uniqueIndex:idx_ai_user_key"`
	RequestHash    string `gorm:"size:64;not null"`

	Model    string `gorm:"size:100;not null"`
	Prompt   string `gorm:"type:text;not null"`
	Response string `gorm:"type:text"`

	Status     AIRequestStatus `gorm:"size:20;not null;index"`
	ErrorCode  string          `gorm:"size:100"`
	DurationMS int64

	CreatedAt time.Time
	UpdatedAt time.Time
}
