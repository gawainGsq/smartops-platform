package model

import (
	"time"
)

type AIConversation struct {
	ID        uint                 `json:"id" gorm:"primaryKey"`
	UserID    uint                 `json:"user_id" gorm:"not null"`
	User      *User                `json:"user,omitempty" gorm:"foreignKey:UserID"`
	SessionID string               `json:"session_id" gorm:"size:100;not null"`
	Question  string               `json:"question" gorm:"type:text;not null"`
	Answer    string               `json:"answer" gorm:"type:text"`
	Status    AIConversationStatus `json:"status" gorm:"type:enum('pending','completed','failed');default:'pending'"`
	CreatedAt time.Time            `json:"created_at" gorm:"autoCreateTime"`
}

type AIConversationStatus string

const (
	AIConversationPending   AIConversationStatus = "pending"
	AIConversationCompleted AIConversationStatus = "completed"
	AIConversationFailed    AIConversationStatus = "failed"
)

func (AIConversation) TableName() string {
	return "ai_conversations"
}
