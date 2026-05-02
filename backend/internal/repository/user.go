package repository

import "gorm.io/gorm"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"size:255"`
	Email     string `gorm:"size:255;uniqueIndex"`
	Phone     string `gorm:"size:20;uniqueIndex"`
	Role      string `gorm:"size:50"` // sender, taker, admin
	Password  string `gorm:"size:255"`
	Avatar    string `gorm:"size:500"`
	Balance   float64 `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByID(id uint) (*User, error) {
	var user User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByEmail(email string) (*User, error) {
	var user User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByPhone(phone string) (*User, error) {
	var user User
	if err := r.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) UpdateBalance(id uint, amount float64) error {
	return r.db.Model(&User{}).Where("id = ?", id).Update("balance", gorm.Expr("balance + ?", amount)).Error
}
