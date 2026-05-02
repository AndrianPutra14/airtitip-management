package main

import (
	"airtitip/internal/config"
	"airtitip/internal/handler"
	"airtitip/internal/repository"
	"airtitip/internal/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Load config
	cfg := config.Load()

	// Database connection
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Redis connection
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisURL,
		Password: "",
		DB:       0,
	})

	//SQLStore untuk WhatsApp session
	sqlStore := sqlstore.New(db)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	packageRepo := repository.NewPackageRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	chatRepo := repository.NewChatRepository(db)

	// Initialize services
	usersvc := service.NewUserService(userRepo)
	packageSvc := service.NewPackageService(packageRepo)
	transactionSvc := service.NewTransactionService(transactionRepo, sqlStore)
	messageSvc := service.NewMessageService(chatRepo, rdb)

	// Initialize handlers
	userHandler := handler.NewUserHandler(usersvc)
	packageHandler := handler.NewPackageHandler(packageSvc)
	transactionHandler := handler.NewTransactionHandler(transactionSvc)
	messageHandler := handler.NewMessageHandler(messageSvc)
	walletHandler := handler.NewWalletHandler()

	// Router
	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/healthz", handler.HealthHandler).Methods("GET")

	// API routes
	v1 := r.PathPrefix("/api/v1").Subrouter()
	v1.HandleFunc("/users/profile", userHandler.GetProfile).Methods("GET")
	v1.HandleFunc("/users/profile", userHandler.UpdateProfile).Methods("PUT")
	v1.HandleFunc("/packages", packageHandler.ListPackages).Methods("GET")
	v1.HandleFunc("/packages/{id}", packageHandler.GetPackage).Methods("GET")
	v1.HandleFunc("/packages", packageHandler.CreatePackage).Methods("POST")
	v1.HandleFunc("/packages/{id}", packageHandler.UpdatePackage).Methods("PUT")
	v1.HandleFunc("/packages/{id}/status", packageHandler.UpdateStatus).Methods("PUT")
	v1.HandleFunc("/transactions", transactionHandler.CreateTransaction).Methods("POST")
	v1.HandleFunc("/transactions", transactionHandler.ListTransactions).Methods("GET")
	v1.HandleFunc("/transactions/{id}", transactionHandler.GetTransaction).Methods("GET")
	v1.HandleFunc("/payments/webhook", transactionHandler.Webhook).Methods("POST")
	v1.HandleFunc("/messages", messageHandler.SendMessage).Methods("POST")
	v1.HandleFunc("/messages", messageHandler.ListMessages).Methods("GET")
	v1.HandleFunc("/messages/{chatId}", messageHandler.GetChatMessages).Methods("GET")
	v1.HandleFunc("/wallet/balance", walletHandler.GetBalance).Methods("GET")
	v1.HandleFunc("/wallet/topup", walletHandler.TopUp).Methods("POST")
	v1.HandleFunc("/wallet/withdraw", walletHandler.Withdraw).Methods("POST")

	// Start server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.Port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited properly")
}
