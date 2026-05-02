package handler

import (
	"airtitip/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type TransactionHandler struct {
	txSvc *service.TransactionService
}

func NewTransactionHandler(txSvc *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{txSvc: txSvc}
}

type TransactionResponse struct {
	ID               uint     `json:"id"`
	OrderID          string   `json:"order_id"`
	UserID           uint     `json:"user_id"`
	PackageID        uint     `json:"package_id"`
	ReceiverName     string   `json:"receiver_name"`
	ReceiverPhone    string   `json:"receiver_phone"`
	ReceiverAddress  string   `json:"receiver_address"`
	PickupAddress    string   `json:"pickup_address"`
	DropoffAddress   string   `json:"dropoff_address"`
	Weight           float64  `json:"weight"`
	Dimensions       string   `json:"dimensions"`
	PackageValue     float64  `json:"package_value"`
	TotalPrice       float64  `json:"total_price"`
	PaymentStatus    string   `json:"payment_status"`
	ShippingStatus   string   `json:"shipping_status"`
	Notes            string   `json:"notes"`
	proofOfPayment   string   `json:"proof_of_payment"`
	MidtransToken    string   `json:"midtrans_token"`
	MidtransURL      string   `json:"midtrans_url"`
	TakerID          *uint    `json:"taker_id,omitempty"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`
}

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	var req struct {
		PackageID        uint    `json:"package_id" binding:"required"`
		ReceiverName     string  `json:"receiver_name" binding:"required"`
		ReceiverPhone    string  `json:"receiver_phone" binding:"required"`
		ReceiverAddress  string  `json:"receiver_address" binding:"required"`
		PickupAddress    string  `json:"pickup_address" binding:"required"`
		DropoffAddress   string  `json:"dropoff_address" binding:"required"`
		Weight           float64 `json:"weight" binding:"required"`
		Dimensions       string  `json:"dimensions"`
		PackageValue     float64 `json:"package_value"`
		Notes            string  `json:"notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	tx, err := h.txSvc.CreateTransaction(
		userID,
		req.PackageID,
		req.ReceiverName, req.ReceiverPhone, req.ReceiverAddress,
		req.PickupAddress, req.DropoffAddress,
		req.Weight, req.Dimensions, req.PackageValue, req.Notes,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := TransactionResponse{
		ID:               tx.ID,
		OrderID:          tx.OrderID,
		UserID:           tx.UserID,
		PackageID:        tx.PackageID,
		ReceiverName:     tx.ReceiverName,
		ReceiverPhone:    tx.ReceiverPhone,
		ReceiverAddress:  tx.ReceiverAddress,
		PickupAddress:    tx.PickupAddress,
		DropoffAddress:   tx.DropoffAddress,
		Weight:           tx.Weight,
		Dimensions:       tx.Dimensions,
		PackageValue:     tx.PackageValue,
		PaymentStatus:    tx.PaymentStatus,
		ShippingStatus:   tx.ShippingStatus,
		Notes:            tx.Notes,
		MidtransToken:    tx.MidtransToken,
		MidtransURL:      tx.MidtransURL,
		CreatedAt:        tx.CreatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(uint)

	transactions, err := h.txSvc.GetUserTransactions(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var responses []TransactionResponse
	for _, tx := range transactions {
		responses = append(responses, TransactionResponse{
			ID:               tx.ID,
			OrderID:          tx.OrderID,
			UserID:           tx.UserID,
			PackageID:        tx.PackageID,
			ReceiverName:     tx.ReceiverName,
			ReceiverPhone:    tx.ReceiverPhone,
			ReceiverAddress:  tx.ReceiverAddress,
			PickupAddress:    tx.PickupAddress,
			DropoffAddress:   tx.DropoffAddress,
			Weight:           tx.Weight,
			Dimensions:       tx.Dimensions,
			PackageValue:     tx.PackageValue,
			TotalPrice:       tx.TotalPrice,
			PaymentStatus:    tx.PaymentStatus,
			ShippingStatus:   tx.ShippingStatus,
			Notes:            tx.Notes,
			MidtransToken:    tx.MidtransToken,
			MidtransURL:      tx.MidtransURL,
			TakerID:          tx.TakerID,
			CreatedAt:        tx.CreatedAt.String(),
			UpdatedAt:        tx.UpdatedAt.String(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (h *TransactionHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid transaction ID", http.StatusBadRequest)
		return
	}

	tx, err := h.txSvc.GetTransaction(uint(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := TransactionResponse{
		ID:               tx.ID,
		OrderID:          tx.OrderID,
		UserID:           tx.UserID,
		PackageID:        tx.PackageID,
		ReceiverName:     tx.ReceiverName,
		ReceiverPhone:    tx.ReceiverPhone,
		ReceiverAddress:  tx.ReceiverAddress,
		PickupAddress:    tx.PickupAddress,
		DropoffAddress:   tx.DropoffAddress,
		Weight:           tx.Weight,
		Dimensions:       tx.Dimensions,
		PackageValue:     tx.PackageValue,
		TotalPrice:       tx.TotalPrice,
		PaymentStatus:    tx.PaymentStatus,
		ShippingStatus:   tx.ShippingStatus,
		Notes:            tx.Notes,
		MidtransToken:    tx.MidtransToken,
		MidtransURL:      tx.MidtransURL,
		TakerID:          tx.TakerID,
		CreatedAt:        tx.CreatedAt.String(),
		UpdatedAt:        tx.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *TransactionHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid transaction ID", http.StatusBadRequest)
		return
	}

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	tx, err := h.txSvc.UpdateShippingStatus(uint(id), req.Status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := TransactionResponse{
		ID:               tx.ID,
		OrderID:          tx.OrderID,
		UserID:           tx.UserID,
		PackageID:        tx.PackageID,
		ReceiverName:     tx.ReceiverName,
		ReceiverPhone:    tx.ReceiverPhone,
		ReceiverAddress:  tx.ReceiverAddress,
		PickupAddress:    tx.PickupAddress,
		DropoffAddress:   tx.DropoffAddress,
		Weight:           tx.Weight,
		Dimensions:       tx.Dimensions,
		PackageValue:     tx.PackageValue,
		TotalPrice:       tx.TotalPrice,
		PaymentStatus:    tx.PaymentStatus,
		ShippingStatus:   tx.ShippingStatus,
		Notes:            tx.Notes,
		MidtransToken:    tx.MidtransToken,
		MidtransURL:      tx.MidtransURL,
		TakerID:          tx.TakerID,
		CreatedAt:        tx.CreatedAt.String(),
		UpdatedAt:        tx.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
