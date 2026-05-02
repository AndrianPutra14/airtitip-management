package models

import "gorm.io/gorm"

type Traveler struct {
	gorm.Model
	ID           string  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID       string  `json:"user_id" binding:"required"`
	RouteFrom    string  `json:"route_from" binding:"required"`
	RouteTo      string  `json:"route_to" binding:"required"`
	DepartureDate string `json:"departure_date" binding:"required"`
	ReturnDate   string  `json:"return_date"`
	Capacity     float64 `json:"capacity" binding:"required"` // max weight in kg
	Status       string  `json:"status" gorm:"default:'available'"` // available, booked, completed, cancelled
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
}

type CreateTravelerRequest struct {
	RouteFrom    string  `json:"route_from" binding:"required"`
	RouteTo      string  `json:"route_to" binding:"required"`
	DepartureDate string `json:"departure_date" binding:"required"`
	ReturnDate   string  `json:"return_date"`
	Capacity     float64 `json:"capacity" binding:"required"`
}