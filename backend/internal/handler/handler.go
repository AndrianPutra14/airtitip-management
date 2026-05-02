package handler

import (
	"airtitip/internal/service"
	"net/http"
)

type Handler struct {
	userSvc      *service.UserService
	packageSvc   *service.PackageService
	txSvc        *service.TransactionService
	messageSvc   *service.MessageService
	walletSvc    *service.WalletService
}

func NewHandler(userSvc *service.UserService, packageSvc *service.PackageService,
	txSvc *service.TransactionService, messageSvc *service.MessageService) *Handler {
	return &Handler{
		userSvc:    userSvc,
		packageSvc: packageSvc,
		txSvc:      txSvc,
		messageSvc: messageSvc,
	}
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","service":"airtitip-api"}`))
}
