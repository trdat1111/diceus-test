package repository

import "diceus-test/internal/model"

type MessageRepositoryInterface interface {
	GetUnsentMessages(limit int) ([]model.Message, error)
	MarkAsSent(id int, messageID string) error
	GetSentMessages() ([]model.SentMessage, error)
}