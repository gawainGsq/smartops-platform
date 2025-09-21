package model

import (
	"time"

	"gorm.io/gorm"
)

type Server struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	IPAddress string         `json:"ip_address" gorm:"size:45;not null"`
	Hostname  string         `json:"hostname" gorm:"size:255"`
	OSType    string         `json:"os_type" gorm:"size:50"`
	OSVersion string         `json:"os_version" gorm:"size:100"`
	CPUCores  int            `json:"cpu_cores"`
	MemoryGB  float64        `json:"memory_gb" gorm:"type:decimal(10,2)"`
	DiskGB    float64        `json:"disk_gb" gorm:"type:decimal(10,2)"`
	Status    ServerStatus   `json:"status" gorm:"type:enum('online','offline','unknown');default:'unknown'"`
	GroupID   *uint          `json:"group_id"`
	Group     *ServerGroup   `json:"group,omitempty" gorm:"foreignKey:GroupID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type ServerGroup struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Description string         `json:"description" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type ServerStatus string

const (
	StatusOnline  ServerStatus = "online"
	StatusOffline ServerStatus = "offline"
	StatusUnknown ServerStatus = "unknown"
)

func (Server) TableName() string {
	return "servers"
}

func (ServerGroup) TableName() string {
	return "server_groups"
}
