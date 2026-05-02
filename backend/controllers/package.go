package controllers

import (
	"airtitip-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreatePackage(c *gin.Context) {
	userID := c.GetString("user_id")
	var req models.CreatePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	packageObj := models.Package{
		SenderID:    userID,
		Title:       req.Title,
		Description: req.Description,
		Weight:      req.Weight,
		Dimensions:  req.Dimensions,
		PickupAddr:  req.PickupAddr,
		DropoffAddr: req.DropoffAddr,
		PickupLat:   req.PickupLat,
		PickupLng:   req.PickupLng,
		DropoffLat:  req.DropoffLat,
		DropoffLng:  req.DropoffLng,
		Price:       req.Price,
		ImageURL:    req.ImageURL,
		Status:      "available",
	}

	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&packageObj).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create package"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"package": packageObj})
}

func ListPackages(c *gin.Context) {
	var packages []models.Package
	db := c.MustGet("db").(*gorm.DB)
	
	// Filter by status if provided
	status := c.Query("status")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	
	// Filter by sender if user is sender
	userID := c.GetString("user_id")
	userType := c.GetString("user_type")
	if userType == "sender" {
		db = db.Where("sender_id = ?", userID)
	}
	
	if err := db.Find(&packages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch packages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"packages": packages})
}

func GetPackage(c *gin.Context) {
	id := c.Param("id")
	var packageObj models.Package
	db := c.MustGet("db").(*gorm.DB)
	if err := db.Where("id = ?", id).First(&packageObj).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"package": packageObj})
}

func UpdatePackage(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	
	var req models.Package
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	
	// Verify ownership
	var existing models.Package
	if err := db.Where("id = ? AND sender_id = ?", id, userID).First(&existing).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to update this package"})
		return
	}

	if err := db.Model(&models.Package{}).Where("id = ?", id).Updates(req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update package"})
		return
	}

	var updated models.Package
	db.Where("id = ?", id).First(&updated)
	c.JSON(http.StatusOK, gin.H{"package": updated})
}

func DeletePackage(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	
	db := c.MustGet("db").(*gorm.DB)
	
	// Verify ownership and status
	var packageObj models.Package
	if err := db.Where("id = ? AND sender_id = ? AND status = ?", id, userID, "available").First(&packageObj).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot delete this package"})
		return
	}

	if err := db.Delete(&packageObj).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete package"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Package deleted successfully"})
}