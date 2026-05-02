package handler

import (
	"encoding/json"
	"net/http"
)

type WalletHandler struct{}

type WalletResponse struct {
	Balance float64 `json:"balance"`
}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	// TODO: Get actual balance from database
	// For now, return dummy data
	response := WalletResponse{
		Balance: 500000.0, // dummy balance
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type TopUpRequest struct {
	Amount float64 `json:"amount" binding:"required"`
}

func (h *WalletHandler) TopUp(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	var req TopUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Implement top-up logic
	// Create Midtrans transaction, handle webhook, etc.

	response := map[string]interface{}{
		"message": "Top-up requested successfully",
		"amount":  req.Amount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type WithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required"`
}

func (h *WalletHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	var req WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Implement withdraw logic
	// Validate balance, create withdrawal request, etc.

	response := map[string]interface{}{
		"message": "Withdrawal requested successfully",
		"amount":  req.Amount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
