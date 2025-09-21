package model

import (
	"time"
)

type OperationLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"not null"`
	User         *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Action       string    `json:"action" gorm:"size:100;not null"`
	ResourceType string    `json:"resource_type" gorm:"size:50;not null"`
	ResourceID   *uint     `json:"resource_id"`
	Details      JSON      `json:"details" gorm:"type:json"`
	IPAddress    string    `json:"ip_address" gorm:"size:45"`
	UserAgent    string    `json:"user_agent" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
}

func (OperationLog) TableName() string {
	return "operation_logs"
}
