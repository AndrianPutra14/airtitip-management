package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"airtitip/internal/config"
	"airtitip/internal/repository"
	"airtitip/internal/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitApp(cfg *config.Config) (http.Handler, error) {
	// Database connection
	dsn := cfg.DBUser + ":" + cfg.DBPassword + "@tcp(" + cfg.DBHost + ":" + cfg.DBPort + ")/" + cfg.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto migrate
	err = db.AutoMigrate(
		&repository.User{},
		&repository.Package{},
		&repository.Transaction{},
		&repository.Chat{},
		&repository.Message{},
		&repository.Cache{},
	)
	if err != nil {
		return nil, err
	}

	// Redis connection
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisURL,
		Password: "",
		DB:       0,
	})

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	packageRepo := repository.NewPackageRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	chatRepo := repository.NewChatRepository(db)

	// Initialize services
	userSvc := service.NewUserService(userRepo)
	packageSvc := service.NewPackageService(packageRepo)
	transactionSvc := service.NewTransactionService(transactionRepo, repository.NewSQLStore(db))
	messageSvc := service.NewMessageService(chatRepo, rdb)

	// Initialize handlers
	userHandler := NewUserHandler(userSvc)
	packageHandler := NewPackageHandler(packageSvc)
	transactionHandler := NewTransactionHandler(transactionSvc)
	messageHandler := NewMessageHandler(messageSvc)
	walletHandler := &WalletHandler{}

	// Create router
	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/healthz", HealthHandler).Methods("GET")

	// API routes
	v1 := r.PathPrefix("/api/v1").Subrouter()

	// User routes
	v1.HandleFunc("/users/profile", userHandler.GetProfile).Methods("GET")
	v1.HandleFunc("/users/profile", userHandler.UpdateProfile).Methods("PUT")

	// Package routes
	v1.HandleFunc("/packages", packageHandler.ListPackages).Methods("GET")
	v1.HandleFunc("/packages", packageHandler.CreatePackage).Methods("POST")
	v1.HandleFunc("/packages/{id}", packageHandler.GetPackage).Methods("GET")
	v1.HandleFunc("/packages/{id}", packageHandler.UpdatePackage).Methods("PUT")
	v1.HandleFunc("/packages/{id}/status", packageHandler.UpdateStatus).Methods("PUT")

	// Transaction routes
	v1.HandleFunc("/transactions", transactionHandler.CreateTransaction).Methods("POST")
	v1.HandleFunc("/transactions", transactionHandler.ListTransactions).Methods("GET")
	v1.HandleFunc("/transactions/{id}", transactionHandler.GetTransaction).Methods("GET")
	v1.HandleFunc("/transactions/{id}/status", transactionHandler.UpdateStatus).Methods("PUT")

	// Message routes
	v1.HandleFunc("/messages", messageHandler.SendMessage).Methods("POST")
	v1.HandleFunc("/messages", messageHandler.ListMessages).Methods("GET")
	v1.HandleFunc("/messages/{chat_id}", messageHandler.GetChatMessages).Methods("GET")

	// Wallet routes
	v1.HandleFunc("/wallet/balance", walletHandler.GetBalance).Methods("GET")
	v1.HandleFunc("/wallet/topup", walletHandler.TopUp).Methods("POST")
	v1.HandleFunc("/wallet/withdraw", walletHandler.Withdraw).Methods("POST")

	return r, nil
}
