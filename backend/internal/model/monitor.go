package model

import (
	"time"
)

type MonitorMetric struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	ServerID   uint       `json:"server_id" gorm:"not null"`
	Server     *Server    `json:"server,omitempty" gorm:"foreignKey:ServerID"`
	MetricType MetricType `json:"metric_type" gorm:"type:enum('cpu','memory','disk','network');not null"`
	Value      float64    `json:"value" gorm:"type:decimal(15,4);not null"`
	Timestamp  time.Time  `json:"timestamp" gorm:"autoCreateTime"`
}

type AlertRule struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	Name       string     `json:"name" gorm:"size:100;not null"`
	MetricType MetricType `json:"metric_type" gorm:"type:enum('cpu','memory','disk','network');not null"`
	Threshold  float64    `json:"threshold" gorm:"type:decimal(15,4);not null"`
	Operator   Operator   `json:"operator" gorm:"type:enum('>','<','>=','<=');not null"`
	IsActive   bool       `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time  `json:"created_at"`
}

type Alert struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	RuleID      uint        `json:"rule_id" gorm:"not null"`
	Rule        *AlertRule  `json:"rule,omitempty" gorm:"foreignKey:RuleID"`
	ServerID    uint        `json:"server_id" gorm:"not null"`
	Server      *Server     `json:"server,omitempty" gorm:"foreignKey:ServerID"`
	MetricValue float64     `json:"metric_value" gorm:"type:decimal(15,4);not null"`
	Status      AlertStatus `json:"status" gorm:"type:enum('active','resolved');default:'active'"`
	TriggeredAt time.Time   `json:"triggered_at" gorm:"autoCreateTime"`
	ResolvedAt  *time.Time  `json:"resolved_at"`
}

type MetricType string

const (
	MetricCPU     MetricType = "cpu"
	MetricMemory  MetricType = "memory"
	MetricDisk    MetricType = "disk"
	MetricNetwork MetricType = "network"
)

type Operator string

const (
	OpGreaterThan        Operator = ">"
	OpLessThan           Operator = "<"
	OpGreaterThanOrEqual Operator = ">="
	OpLessThanOrEqual    Operator = "<="
)

type AlertStatus string

const (
	AlertActive   AlertStatus = "active"
	AlertResolved AlertStatus = "resolved"
)

func (MonitorMetric) TableName() string {
	return "monitor_metrics"
}

func (AlertRule) TableName() string {
	return "alert_rules"
}

func (Alert) TableName() string {
	return "alerts"
}
