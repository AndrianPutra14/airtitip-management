package models

import "gorm.io/gorm"

type Booking struct {
	gorm.Model
	ID         string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	PackageID  string `json:"package_id" binding:"required"`
	TravelerID string `json:"traveler_id" binding:"required"`
	SenderID   string `json:"sender_id" binding:"required"`
	Status     string `json:"status" gorm:"default:'pending'"` // pending, confirmed, in_transit, delivered, cancelled
	Price      float64 `json:"price" binding:"required"`
}

type CreateBookingRequest struct {
	PackageID  string  `json:"package_id" binding:"required"`
	TravelerID string  `json:"traveler_id" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
}

type UpdateBookingStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending confirmed in_transit delivered cancelled"`
}