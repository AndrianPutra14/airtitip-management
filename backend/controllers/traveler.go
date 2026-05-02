package controllers

import (
	"airtitip-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateTraveler(c *gin.Context) {
	userID := c.GetString("user_id")
	var req models.CreateTravelerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	traveler := models.Traveler{
		UserID:        userID,
		RouteFrom:     req.RouteFrom,
		RouteTo:       req.RouteTo,
		DepartureDate: req.DepartureDate,
		ReturnDate:    req.ReturnDate,
		Capacity:      req.Capacity,
		Status:        "available",
	}

	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&traveler).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create traveler profile"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"traveler": traveler})
}

func ListTravelers(c *gin.Context) {
	var travelers []models.Traveler
	db := c.MustGet("db").(*gorm.DB)
	
	// Filter by status if provided
	status := c.Query("status")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	
	// Filter by route if provided
	routeFrom := c.Query("route_from")
	if routeFrom != "" {
		db = db.Where("route_from LIKE ?", "%"+routeFrom+"%")
	}
	
	routeTo := c.Query("route_to")
	if routeTo != "" {
		db = db.Where("route_to LIKE ?", "%"+routeTo+"%")
	}
	
	if err := db.Find(&travelers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch travelers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"travelers": travelers})
}

func GetTraveler(c *gin.Context) {
	id := c.Param("id")
	var traveler models.Traveler
	db := c.MustGet("db").(*gorm.DB)
	if err := db.Where("id = ?", id).First(&traveler).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Traveler not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"traveler": traveler})
}