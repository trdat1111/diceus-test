package repository

import (
	"database/sql"
	"time"

	"diceus-test/internal/model"
)

type MessageRepository struct {
	db *sql.DB
}

var _ MessageRepositoryInterface = (*MessageRepository)(nil)

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) GetUnsentMessages(limit int) ([]model.Message, error) {
	query := `
		SELECT id, ` + "`to`" + `, content, is_sent, message_id, sent_at, created_at, updated_at 
		FROM messages 
		WHERE is_sent = FALSE 
		ORDER BY created_at ASC 
		LIMIT ?
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.Message
	for rows.Next() {
		var msg model.Message
		err := rows.Scan(
			&msg.ID,
			&msg.To,
			&msg.Content,
			&msg.IsSent,
			&msg.MessageID,
			&msg.SentAt,
			&msg.CreatedAt,
			&msg.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *MessageRepository) MarkAsSent(id int, messageID string) error {
	query := `
		UPDATE messages 
		SET is_sent = TRUE, message_id = ?, sent_at = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`

	_, err := r.db.Exec(query, messageID, time.Now(), id)
	return err
}

func (r *MessageRepository) GetSentMessages() ([]model.SentMessage, error) {
	query := `
		SELECT id, ` + "`to`" + `, content, message_id, sent_at 
		FROM messages 
		WHERE is_sent = TRUE 
		ORDER BY sent_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.SentMessage
	for rows.Next() {
		var msg model.SentMessage
		err := rows.Scan(
			&msg.ID,
			&msg.To,
			&msg.Content,
			&msg.MessageID,
			&msg.SentAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}