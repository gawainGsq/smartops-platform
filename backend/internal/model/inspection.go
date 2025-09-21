package model

import (
	"time"
)

type Inspection struct {
	ID          uint             `json:"id" gorm:"primaryKey"`
	ServerID    uint             `json:"server_id" gorm:"not null"`
	Server      *Server          `json:"server,omitempty" gorm:"foreignKey:ServerID"`
	InspectorID uint             `json:"inspector_id" gorm:"not null"`
	Inspector   *User            `json:"inspector,omitempty" gorm:"foreignKey:InspectorID"`
	Status      InspectionStatus `json:"status" gorm:"type:enum('pending','running','completed','failed');default:'pending'"`
	StartedAt   time.Time        `json:"started_at" gorm:"autoCreateTime"`
	CompletedAt *time.Time       `json:"completed_at"`
	Result      JSON             `json:"result" gorm:"type:json"`
}

type InspectionStatus string

const (
	InspectionPending   InspectionStatus = "pending"
	InspectionRunning   InspectionStatus = "running"
	InspectionCompleted InspectionStatus = "completed"
	InspectionFailed    InspectionStatus = "failed"
)

func (Inspection) TableName() string {
	return "inspections"
}
