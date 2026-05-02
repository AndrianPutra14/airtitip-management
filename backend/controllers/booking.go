package controllers

import (
	"airtitip-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	userType := c.GetString("user_type")
	
	// Only senders can create bookings
	if userType != "sender" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only senders can create bookings"})
		return
	}
	
	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify package exists and is available
	var packageObj models.Package
	db := c.MustGet("db").(*gorm.DB)
	if err := db.Where("id = ? AND status = ?", req.PackageID, "available").First(&packageObj).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Package not available for booking"})
		return
	}

	// Verify traveler exists and is available
	var traveler models.Traveler
	if err := db.Where("id = ? AND status = ?", req.TravelerID, "available").First(&traveler).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Traveler not available for booking"})
		return
	}

	booking := models.Booking{
		PackageID:  req.PackageID,
		TravelerID: req.TravelerID,
		SenderID:   userID,
		Status:     "pending",
		Price:      req.Price,
	}

	if err := db.Create(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create booking"})
		return
	}

	// Update package and traveler status to booked
	db.Model(&packageObj).Update("status", "booked")
	db.Model(&traveler).Update("status", "booked")

	c.JSON(http.StatusCreated, gin.H{"booking": booking})
}

func ListBookings(c *gin.Context) {
	userID := c.GetString("user_id")
	userType := c.GetString("user_type")
	
	var bookings []models.Booking
	db := c.MustGet("db").(*gorm.DB)
	
	if userType == "sender" {
		db = db.Where("sender_id = ?", userID)
	} else if userType == "traveler" {
		// Get traveler ID first
		var traveler models.Traveler
		db.Where("user_id = ?", userID).First(&traveler)
		db = db.Where("traveler_id = ?", traveler.ID)
	}
	
	// Filter by status if provided
	status := c.Query("status")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	
	if err := db.Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

func GetBooking(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	userType := c.GetString("user_type")
	
	var booking models.Booking
	db := c.MustGet("db").(*gorm.DB)
	
	if err := db.Where("id = ?", id).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}
	
	// Verify user has access to this booking
	if userType == "sender" && booking.SenderID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to view this booking"})
		return
	} else if userType == "traveler" {
		var traveler models.Traveler
		db.Where("user_id = ? AND id = ?", userID, booking.TravelerID).First(&traveler)
		if traveler.ID == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to view this booking"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"booking": booking})
}

func UpdateBookingStatus(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	userType := c.GetString("user_type")
	
	var req models.UpdateBookingStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var booking models.Booking
	db := c.MustGet("db").(*gorm.DB)
	
	if err := db.Where("id = ?", id).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}
	
	// Verify user has permission to update status
	if userType == "sender" && booking.SenderID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to update this booking"})
		return
	} else if userType == "traveler" {
		var traveler models.Traveler
		db.Where("user_id = ? AND id = ?", userID, booking.TravelerID).First(&traveler)
		if traveler.ID == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to update this booking"})
			return
		}
	}

	// Update booking status
	if err := db.Model(&booking).Update("status", req.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update booking status"})
		return
	}

	// Update package status if delivered or cancelled
	if req.Status == "delivered" || req.Status == "cancelled" {
		db.Model(&models.Package{}).Where("id = ?", booking.PackageID).Update("status", req.Status)
	}

	// Update traveler status if delivered or cancelled
	if req.Status == "delivered" || req.Status == "cancelled" {
		db.Model(&models.Traveler{}).Where("id = ?", booking.TravelerID).Update("status", "available")
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking status updated successfully"})
}