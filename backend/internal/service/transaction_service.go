package service

import (
	"airtitip/internal/repository"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type TransactionService struct {
	repo   *repository.TransactionRepository
	sqlStore *repository.SQLStore
}

func NewTransactionService(repo *repository.TransactionRepository, sqlStore *repository.SQLStore) *TransactionService {
	return &TransactionService{
		repo:     repo,
		sqlStore: sqlStore,
	}
}

func generateOrderID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "TRX-" + base64.URLEncoding.EncodeToString(b)
}

func (s *TransactionService) CreateTransaction(
	userID uint,
	packageID uint,
	receiverName, receiverPhone, receiverAddress, pickupAddress, dropoffAddress string,
	weight float64, dimensions string, packageValue float64, notes string,
) (*repository.Transaction, error) {
	// Create transaction
	tx := &repository.Transaction{
		OrderID:          generateOrderID(),
		UserID:           userID,
		PackageID:        packageID,
		ReceiverName:     receiverName,
		ReceiverPhone:    receiverPhone,
		ReceiverAddress:  receiverAddress,
		PickupAddress:    pickupAddress,
		DropoffAddress:   dropoffAddress,
		Weight:           weight,
		Dimensions:       dimensions,
		PackageValue:     packageValue,
		Notes:            notes,
		PaymentStatus:    "pending",
		ShippingStatus:   "pending",
		TakerID:          nil,
	}

	if err := s.repo.Create(tx); err != nil {
		return nil, errors.New("failed to create transaction")
	}

	return tx, nil
}

func (s *TransactionService) GetTransaction(id uint) (*repository.Transaction, error) {
	tx, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("transaction not found")
	}
	return tx, nil
}

func (s *TransactionService) GetUserTransactions(userID uint) ([]repository.Transaction, error) {
	return s.repo.ListByUserID(userID)
}

func (s *TransactionService) GetTakerTransactions(takerID uint) ([]repository.Transaction, error) {
	return s.repo.ListByTakerID(takerID)
}

func (s *TransactionService) AssignTaker(txID, takerID uint) (*repository.Transaction, error) {
	tx, err := s.repo.FindByID(txID)
	if err != nil {
		return nil, errors.New("transaction not found")
	}

	if tx.TakerID != nil {
		return nil, errors.New("transaction already assigned to a taker")
	}

	if err := s.repo.AssignTaker(txID, takerID); err != nil {
		return nil, errors.New("failed to assign taker")
	}

	tx.TakerID = &takerID
	return tx, nil
}

func (s *TransactionService) UpdateShippingStatus(txID uint, status string) (*repository.Transaction, error) {
	if !isValidShippingStatus(status) {
		return nil, errors.New("invalid shipping status")
	}

	tx, err := s.repo.FindByID(txID)
	if err != nil {
		return nil, errors.New("transaction not found")
	}

	if err := s.repo.UpdateStatus(txID, status); err != nil {
		return nil, errors.New("failed to update shipping status")
	}

	tx.ShippingStatus = status
	return tx, nil
}

func isValidShippingStatus(status string) bool {
	validStatuses := []string{"pending", "accepted", "picked_up", "in_transit", "delivered", "cancelled"}
	for _, s := range validStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func hashingPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (s *TransactionService) ProcessPayment(tx *repository.Transaction, midtransToken string, midtransURL string) error {
	// Store payment info
	tx.PaymentStatus = "paid"
	tx.MidtransToken = midtransToken
	tx.MidtransURL = midtransURL
	tx.proofOfPayment = midtransToken

	if err := s.repo.Update(tx); err != nil {
		return errors.New("failed to process payment")
	}

	// Update WhatsApp session
	if err := s.sqlStore.Set("payment_"+tx.OrderID, "paid", 24*time.Hour); err != nil {
		return errors.New("failed to update WhatsApp session")
	}

	return nil
}
