package repository

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID               uint      `gorm:"primaryKey"`
	OrderID          string    `gorm:"size:100;uniqueIndex"`
	UserID           uint      `gorm:"index"`
	PackageID        uint      `gorm:"index"`
	ReceiverName     string    `gorm:"size:255"`
	ReceiverPhone    string    `gorm:"size:20"`
	ReceiverAddress  string    `gorm:"type:text"`
	PickupAddress    string    `gorm:"type:text"`
	DropoffAddress   string    `gorm:"type:text"`
	Weight           float64   `gorm:"default:0"`     // in kg
	Dimensions       string    `gorm:"size:100"`      // "L x W x H cm"
	PackageValue     float64   `gorm:"default:0"`
	TotalPrice       float64   `gorm:"default:0"`
	PaymentStatus    string    `gorm:"size:50;default:pending"` // pending, paid, failed, refunded
	ShippingStatus   string    `gorm:"size:50;default:pending"` // pending, accepted, picked_up, in_transit, delivered, cancelled
	Notes            string    `gorm:"type:text"`
	proofOfPayment   string    `gorm:"size:500"`
	MidtransToken    string    `gorm:"size:255"`
	MidtransURL      string    `gorm:"size:500"`
	TakerID          *uint     `gorm:"index"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) FindByID(id uint) (*Transaction, error) {
	var tx Transaction
	if err := r.db.Where("id = ?", id).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *TransactionRepository)FindByOrderID(orderID string) (*Transaction, error) {
	var tx Transaction
	if err := r.db.Where("order_id = ?", orderID).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *TransactionRepository) ListByUserID(userID uint) ([]Transaction, error) {
	var transactions []Transaction
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

func (r *TransactionRepository) ListByTakerID(takerID uint) ([]Transaction, error) {
	var transactions []Transaction
	if err := r.db.Where("taker_id = ?", takerID).Order("created_at DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

func (r *TransactionRepository) Create(tx *Transaction) error {
	return r.db.Create(tx).Error
}

func (r *TransactionRepository) Update(tx *Transaction) error {
	return r.db.Save(tx).Error
}

func (r *TransactionRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&Transaction{}).Where("id = ?", id).Update("shipping_status", status).Error
}

func (r *TransactionRepository) AssignTaker(txID uint, takerID uint) error {
	return r.db.Model(&Transaction{}).Where("id = ?", txID).Update("taker_id", takerID).Error
}
