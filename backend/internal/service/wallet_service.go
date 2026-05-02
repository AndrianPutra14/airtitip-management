package service

import (
	"airtitip/internal/repository"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v9"
)

type WalletService struct {
	userRepo *repository.UserRepository
	rdb      *redis.Client
}

func NewWalletService(userRepo *repository.UserRepository, rdb *redis.Client) *WalletService {
	return &WalletService{
		userRepo: userRepo,
		rdb:      rdb,
	}
}

func (s *WalletService) GetBalance(userID uint) (float64, error) {
	// Try Redis cache first
	cacheKey := fmt.Sprintf("wallet:balance:%d", userID)
	result, err := s.rdb.Get(cacheKey).Result()
	if err == nil {
		var balance float64
		fmt.Sscanf(result, "%f", &balance)
		return balance, nil
	}

	// Fetch from database
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return 0, errors.New("user not found")
	}

	// Cache for 5 minutes
	s.rdb.Set(cacheKey, fmt.Sprintf("%.2f", user.Balance), 5*time.Minute)

	return user.Balance, nil
}

type TopUpRequest struct {
	Amount      float64 `json:"amount"`
	PaymentType string  `json:"payment_type"` // midtrans, bank_transfer
}

func (s *WalletService) TopUp(userID uint, req TopUpRequest) (string, error) {
	// Create Midtrans transaction
	// In production, you would call Midtrans API here

	orderID := fmt.Sprintf("TOPUP-%d-%d", userID, time.Now().Unix())

	// Store pending transaction in Redis
	cacheKey := fmt.Sprintf("wallet:topup:%s", orderID)
	s.rdb.Set(cacheKey, fmt.Sprintf("%.2f", req.Amount), 24*time.Hour)

	// Return Midtrans server URL for payment redirect
	// In production, this would be the actual Midtrans transaction URL
	return fmt.Sprintf("https://app.midtrans.com/snap/v4/transactions/%s", orderID), nil
}

func (s *WalletService) ProcessTopUpWebhook(orderID string, status string) error {
	// Parse webhook from Midtrans
	// Update user balance based on payment status

	cacheKey := fmt.Sprintf("wallet:topup:%s", orderID)
	result, err := s.rdb.Get(cacheKey).Result()
	if err != nil {
		return errors.New("top-up transaction not found")
	}

	var amount float64
	fmt.Sscanf(result, "%f", &amount)

	if status == "capture" || status == "settlement" {
		// Get user ID from orderID
		userID := getUserIDFromOrderID(orderID)

		// Update user balance
		if err := s.userRepo.UpdateBalance(userID, amount); err != nil {
			return err
		}

		// Clear cache
		s.rdb.Del(cacheKey)
	}

	return nil
}

type WithdrawRequest struct {
	Amount   float64 `json:"amount"`
	BankName string  `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

func (s *WalletService) Withdraw(userID uint, req WithdrawRequest) error {
	// Get current balance
	balance, err := s.GetBalance(userID)
	if err != nil {
		return err
	}

	if req.Amount > balance {
		return errors.New("insufficient balance")
	}

	// Create withdrawal request
	// In production, store withdrawal request in database

	return s.userRepo.UpdateBalance(userID, -req.Amount)
}

func getUserIDFromOrderID(orderID string) uint {
	// Parse user ID from orderID
	// OrderID format: TOPUP-<userID>-<timestamp>
	import(
		"strings"
	)
	
	parts := strings.Split(orderID, "-")
	if len(parts) >= 2 {
		if id, err := strconv.ParseUint(parts[1], 10, 64); err == nil {
			return uint(id)
		}
	}
	return 0
}
