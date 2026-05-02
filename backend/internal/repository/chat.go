package repository

import (
	"time"

	"gorm.io/gorm"
)

type Chat struct {
	ID        uint      `gorm:"primaryKey"`
	ThreadID  string    `gorm:"size:100;uniqueIndex"`
	SenderID  uint      `gorm:"index"`
	ReceiverID uint     `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Message struct {
	ID        uint      `gorm:"primaryKey"`
	ChatID    uint      `gorm:"index"`
	SenderID  uint      `gorm:"index"`
	Content   string    `gorm:"type:text"`
	IsRead    bool      `gorm:"default:false"`
	CreatedAt time.Time
}

type ChatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) FindOrCreateChat(senderID, receiverID uint) (*Chat, error) {
	var chat Chat
	err := r.db.Where(
		"(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
		senderID, receiverID, receiverID, senderID,
	).First(&chat).Error

	if err != nil {
		// Create new chat if not found
		newChat := &Chat{
			SenderID:   senderID,
			ReceiverID: receiverID,
		}
		if err := r.db.Create(newChat).Error; err != nil {
			return nil, err
		}
		return newChat, nil
	}

	return &chat, nil
}

func (r *ChatRepository) FindChatByID(id uint) (*Chat, error) {
	var chat Chat
	if err := r.db.Where("id = ?", id).First(&chat).Error; err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *ChatRepository) ListChatsByUserID(userID uint) ([]Chat, error) {
	var chats []Chat
	if err := r.db.Where("sender_id = ? OR receiver_id = ?", userID, userID).Order("updated_at DESC").Find(&chats).Error; err != nil {
		return nil, err
	}
	return chats, nil
}

func (r *ChatRepository) CreateMessage(msg *Message) error {
	return r.db.Create(msg).Error
}

func (r *ChatRepository) GetMessageByID(id uint) (*Message, error) {
	var message Message
	if err := r.db.Where("id = ?", id).First(&message).Error; err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *ChatRepository) ListMessagesByChatID(chatID uint) ([]Message, error) {
	var messages []Message
	if err := r.db.Where("chat_id = ?", chatID).Order("created_at ASC").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *ChatRepository) MarkMessagesAsRead(chatID, userID uint) error {
	return r.db.Model(&Message{}).Where(
		"chat_id = ? AND sender_id != ? AND is_read = ?",
		chatID, userID, false,
	).Update("is_read", true).Error
}
