package handler

import (
	"airtitip/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type MessageHandler struct {
	messageSvc *service.MessageService
}

func NewMessageHandler(messageSvc *service.MessageService) *MessageHandler {
	return &MessageHandler{messageSvc: messageSvc}
}

type MessageResponse struct {
	ID        uint   `json:"id"`
	ChatID    uint   `json:"chat_id"`
	SenderID  uint   `json:"sender_id"`
	Content   string `json:"content"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

func (h *MessageHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	senderID := r.Context().Value("userID").(uint)

	var req struct {
		ReceiverID uint   `json:"receiver_id" binding:"required"`
		Content    string `json:"content" binding:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	message, err := h.messageSvc.SendMessage(senderID, req.ReceiverID, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := MessageResponse{
		ID:        message.ID,
		ChatID:    message.ChatID,
		SenderID:  message.SenderID,
		Content:   message.Content,
		IsRead:    message.IsRead,
		CreatedAt: message.CreatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *MessageHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	chats, err := h.messageSvc.GetChatsByUser(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var responses []map[string]interface{}
	for _, chat := range chats {
		msgs, _ := h.messageSvc.GetMessages(chat.ID)
		response := map[string]interface{}{
			"chat_id":      chat.ID,
			"messages":     msgs,
		}
		responses = append(responses, response)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (h *MessageHandler) GetChatMessages(w http.ResponseWriter, r *http.Request) {
	chatID, err := strconv.Atoi(r.PathValue("chat_id"))
	if err != nil {
		http.Error(w, "invalid chat ID", http.StatusBadRequest)
		return
	}

	messages, err := h.messageSvc.GetChatMessages(uint(chatID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}
