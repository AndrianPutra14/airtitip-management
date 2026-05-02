package models

import "gorm.io/gorm"

type Package struct {
	gorm.Model
	ID          string  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	SenderID    string  `json:"sender_id" binding:"required"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Weight      float64 `json:"weight" binding:"required"`
	Dimensions  string  `json:"dimensions" binding:"required"` // e.g., "20x15x10"
	PickupAddr  string  `json:"pickup_addr" binding:"required"`
	DropoffAddr string  `json:"dropoff_addr" binding:"required"`
	PickupLat   float64 `json:"pickup_lat" binding:"required"`
	PickupLng   float64 `json:"pickup_lng" binding:"required"`
	DropoffLat  float64 `json:"dropoff_lat" binding:"required"`
	DropoffLng  float64 `json:"dropoff_lng" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Status      string  `json:"status" gorm:"default:'available'"` // available, booked, in_transit, delivered, cancelled
	ImageURL    string  `json:"image_url"`
}

type CreatePackageRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Weight      float64 `json:"weight" binding:"required"`
	Dimensions  string  `json:"dimensions" binding:"required"`
	PickupAddr  string  `json:"pickup_addr" binding:"required"`
	DropoffAddr string  `json:"dropoff_addr" binding:"required"`
	PickupLat   float64 `json:"pickup_lat" binding:"required"`
	PickupLng   float64 `json:"pickup_lng" binding:"required"`
	DropoffLat  float64 `json:"dropoff_lat" binding:"required"`
	DropoffLng  float64 `json:"dropoff_lng" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	ImageURL    string  `json:"image_url"`
}