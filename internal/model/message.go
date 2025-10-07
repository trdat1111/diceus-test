package model

import (
	"time"
)

type Message struct {
	ID          int       `json:"id" db:"id"`
	To          string    `json:"to" db:"to"`
	Content     string    `json:"content" db:"content"`
	IsSent      bool      `json:"is_sent" db:"is_sent"`
	MessageID   *string   `json:"message_id,omitempty" db:"message_id"`
	SentAt      *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type MessageRequest struct {
	To      string `json:"to" validate:"required,e164"`
	Content string `json:"content" validate:"required,max=160"`
}

type MessageResponse struct {
	Message   string `json:"message"`
	MessageID string `json:"messageId"`
}

type ServiceStatus struct {
	IsRunning bool `json:"is_running"`
}

type SentMessage struct {
	ID        int       `json:"id"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	MessageID string    `json:"message_id"`
	SentAt    time.Time `json:"sent_at"`
}