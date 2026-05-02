package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID        string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string `json:"name" binding:"required"`
	Email     string `json:"email" binding:"required,email" gorm:"uniqueIndex"`
	Phone     string `json:"phone" binding:"required"`
	Password  string `json:"-" binding:"required,min=6"`
	UserType  string `json:"user_type" binding:"required,oneof=sender traveler"` // sender or traveler
	Avatar    string `json:"avatar"`
	Address   string `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	UserType string `json:"user_type" binding:"required,oneof=sender traveler"`
}