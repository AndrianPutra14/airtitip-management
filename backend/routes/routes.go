package routes

import (
	"airtitip-backend/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		// Auth routes
		api.POST("/auth/register", controllers.Register)
		api.POST("/auth/login", controllers.Login)
		
		// User routes
		api.GET("/users/profile", controllers.GetProfile)
		api.PUT("/users/profile", controllers.UpdateProfile)
		
		// Package routes
		api.POST("/packages", controllers.CreatePackage)
		api.GET("/packages", controllers.ListPackages)
		api.GET("/packages/:id", controllers.GetPackage)
		api.PUT("/packages/:id", controllers.UpdatePackage)
		api.DELETE("/packages/:id", controllers.DeletePackage)
		
		// Traveler routes
		api.POST("/travelers", controllers.CreateTraveler)
		api.GET("/travelers", controllers.ListTravelers)
		api.GET("/travelers/:id", controllers.GetTraveler)
		
		// Booking routes
		api.POST("/bookings", controllers.CreateBooking)
		api.GET("/bookings", controllers.ListBookings)
		api.GET("/bookings/:id", controllers.GetBooking)
		api.PUT("/bookings/:id/status", controllers.UpdateBookingStatus)
	}
}