package service

import (
	"airtitip/internal/repository"
	"errors"
)

type MessageService struct {
	repo   *repository.ChatRepository
	redis  *redis.Client
}

func NewMessageService(repo *repository.ChatRepository, rdb *redis.Client) *MessageService {
	return &MessageService{
		repo:   repo,
		redis:  rdb,
	}
}

func (s *MessageService) SendMessage(senderID, receiverID uint, content string) (*repository.Message, error) {
	// Find or create chat
	chat, err := s.repo.FindOrCreateChat(senderID, receiverID)
	if err != nil {
		return nil, errors.New("failed to find or create chat")
	}

	message := &repository.Message{
		ChatID:   chat.ID,
		SenderID: senderID,
		Content:  content,
		IsRead:   false,
	}

	if err := s.repo.CreateMessage(message); err != nil {
		return nil, errors.New("failed to send message")
	}

	// Cache last message in Redis for real-time
	key := "chat:last:" + string(rune(chat.ID))
	s.redis.Set(key, content, 1*time.Hour)

	return message, nil
}

func (s *MessageService) GetMessages(chatID uint) ([]repository.Message, error) {
	return s.repo.ListMessagesByChatID(chatID)
}

func (s *MessageService) GetChatMessages(chatID uint) ([]repository.Message, error) {
	messages, err := s.repo.ListMessagesByChatID(chatID)
	if err != nil {
		return nil, errors.New("failed to get messages")
	}

	// Mark messages as read
	s.repo.MarkMessagesAsRead(chatID, messages[0].SenderID)

	return messages, nil
}

func (s *MessageService) GetChatsByUser(userID uint) ([]repository.Chat, error) {
	return s.repo.ListChatsByUserID(userID)
}

func (s *MessageService) GetLastMessage(chatID uint) (string, error) {
	key := "chat:last:" + string(rune(chatID))
	result, err := s.redis.Get(key).Result()
	if err != nil {
		return "", errors.New("no last message found")
	}
	return result, nil
}
