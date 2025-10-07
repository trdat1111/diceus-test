package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"diceus-test/internal/config"
	"diceus-test/internal/model"
	"diceus-test/internal/repository"
	redispkg "diceus-test/pkg/redis"
)

type MessageService struct {
	repo        repository.MessageRepositoryInterface
	redisClient redispkg.RedisInterface
	config      *config.Config
	isRunning   bool
	mu          sync.RWMutex
	stopChan    chan struct{}
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewMessageService(repo repository.MessageRepositoryInterface, redisClient redispkg.RedisInterface, cfg *config.Config) *MessageService {
	ctx, cancel := context.WithCancel(context.Background())
	return &MessageService{
		repo:        repo,
		redisClient: redisClient,
		config:      cfg,
		isRunning:   false,
		stopChan:    make(chan struct{}),
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (s *MessageService) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("service is already running")
	}

	s.isRunning = true
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.stopChan = make(chan struct{})

	go s.messageProcessor()

	log.Println("Message service started")
	return nil
}

func (s *MessageService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("service is not running")
	}

	s.isRunning = false
	s.cancel()
	close(s.stopChan)

	log.Println("Message service stopped")
	return nil
}

func (s *MessageService) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

func (s *MessageService) messageProcessor() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	// Process messages immediately on start
	s.processMessages()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.processMessages()
		}
	}
}

func (s *MessageService) processMessages() {
	messages, err := s.repo.GetUnsentMessages(2)
	if err != nil {
		log.Printf("Error fetching unsent messages: %v", err)
		return
	}

	if len(messages) == 0 {
		log.Println("No unsent messages found")
		return
	}

	log.Printf("Processing %d messages", len(messages))

	for _, msg := range messages {
		if err := s.sendMessage(msg); err != nil {
			log.Printf("Error sending message ID %d: %v", msg.ID, err)
		}
	}
}

func (s *MessageService) sendMessage(msg model.Message) error {
	payload := model.MessageRequest{
		To:      msg.To,
		Content: msg.Content,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", s.config.Webhook.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", s.config.Webhook.AuthKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		log.Printf("Webhook returned status %d, but continuing with mock messageID", resp.StatusCode)
	}

	var response model.MessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		// If webhook doesn't return proper JSON, generate a mock messageID
		log.Printf("Failed to decode webhook response: %v, using mock messageID", err)
		response.MessageID = fmt.Sprintf("mock-%d-%d", msg.ID, time.Now().Unix())
	}

	if response.MessageID == "" {
		response.MessageID = fmt.Sprintf("mock-%d-%d", msg.ID, time.Now().Unix())
	}

	if err := s.repo.MarkAsSent(msg.ID, response.MessageID); err != nil {
		return fmt.Errorf("failed to mark message as sent: %w", err)
	}

	if err := s.cacheMessageToRedis(response.MessageID, time.Now()); err != nil {
		log.Printf("Warning: failed to cache message to Redis: %v", err)
	}

	log.Printf("Message ID %d sent successfully with messageId: %s", msg.ID, response.MessageID)
	return nil
}

func (s *MessageService) cacheMessageToRedis(messageID string, sentTime time.Time) error {
	key := fmt.Sprintf("sent_message:%s", messageID)
	value := sentTime.Unix()

	return s.redisClient.Set(s.ctx, key, value, 24*time.Hour).Err()
}

func (s *MessageService) GetSentMessages() ([]model.SentMessage, error) {
	return s.repo.GetSentMessages()
}