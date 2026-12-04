package models

import (
	"time"
	"uuid"
)

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	FirstName   string    `gorm:"type:varchar(100);not null" json:"firstName"`
	LastName    string    `gorm:"type:varchar(100);not null" json:"lastName"`
	PhoneNumber string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"phoneNumber"`
	Password    string    `gorm:"not null" json:"-"`
	Verified    bool      `gorm:"not null;default:false" json:"-"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	Role        UserRole  `gorm:"type:varchar(20);not null;default:user;check:chk_users_role,role IN ('user','admin')" json:"role"`
}
