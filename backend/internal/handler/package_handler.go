package handler

import (
	"airtitip/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type PackageHandler struct {
	packageSvc *service.PackageService
}

func NewPackageHandler(packageSvc *service.PackageService) *PackageHandler {
	return &PackageHandler{packageSvc: packageSvc}
}

type PackageResponse struct {
	ID              uint     `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Price           float64  `json:"price"`
	MaxWeight       float64  `json:"max_weight"`
	MaxDimensions   string   `json:"max_dimensions"`
	ImageURL        string   `json:"image_url"`
	Status          string   `json:"status"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

func (h *PackageHandler) ListPackages(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") == "true"

	packages, err := h.packageSvc.ListPackages(activeOnly)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var responses []PackageResponse
	for _, pkg := range packages {
		responses = append(responses, PackageResponse{
			ID:            pkg.ID,
			Name:          pkg.Name,
			Description:   pkg.Description,
			Price:         pkg.Price,
			MaxWeight:     pkg.MaxWeight,
			MaxDimensions: pkg.MaxDimensions,
			ImageURL:      pkg.ImageURL,
			Status:        pkg.Status,
			CreatedAt:     pkg.CreatedAt.String(),
			UpdatedAt:     pkg.UpdatedAt.String(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (h *PackageHandler) GetPackage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid package ID", http.StatusBadRequest)
		return
	}

	pkg, err := h.packageSvc.GetPackage(uint(id))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := PackageResponse{
		ID:            pkg.ID,
		Name:          pkg.Name,
		Description:   pkg.Description,
		Price:         pkg.Price,
		MaxWeight:     pkg.MaxWeight,
		MaxDimensions: pkg.MaxDimensions,
		ImageURL:      pkg.ImageURL,
		Status:        pkg.Status,
		CreatedAt:     pkg.CreatedAt.String(),
		UpdatedAt:     pkg.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type CreatePackageRequest struct {
	Name          string  `json:"name" binding:"required"`
	Description   string  `json:"description"`
	Price         float64 `json:"price" binding:"required"`
	MaxWeight     float64 `json:"max_weight" binding:"required"`
	MaxDimensions string  `json:"max_dimensions" binding:"required"`
	ImageURL      string  `json:"image_url"`
}

func (h *PackageHandler) CreatePackage(w http.ResponseWriter, r *http.Request) {
	var req CreatePackageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	pkg, err := h.packageSvc.CreatePackage(req.Name, req.Description, req.ImageURL, req.MaxDimensions, req.Price, req.MaxWeight)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := PackageResponse{
		ID:            pkg.ID,
		Name:          pkg.Name,
		Description:   pkg.Description,
		Price:         pkg.Price,
		MaxWeight:     pkg.MaxWeight,
		MaxDimensions: pkg.MaxDimensions,
		ImageURL:      pkg.ImageURL,
		Status:        pkg.Status,
		CreatedAt:     pkg.CreatedAt.String(),
		UpdatedAt:     pkg.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type UpdatePackageRequest struct {
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	MaxWeight     float64 `json:"max_weight"`
	MaxDimensions string  `json:"max_dimensions"`
	ImageURL      string  `json:"image_url"`
}

func (h *PackageHandler) UpdatePackage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid package ID", http.StatusBadRequest)
		return
	}

	var req UpdatePackageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	pkg, err := h.packageSvc.UpdatePackage(uint(id), req.Name, req.Description, req.ImageURL, req.MaxDimensions, req.Price, req.MaxWeight)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := PackageResponse{
		ID:            pkg.ID,
		Name:          pkg.Name,
		Description:   pkg.Description,
		Price:         pkg.Price,
		MaxWeight:     pkg.MaxWeight,
		MaxDimensions: pkg.MaxDimensions,
		ImageURL:      pkg.ImageURL,
		Status:        pkg.Status,
		CreatedAt:     pkg.CreatedAt.String(),
		UpdatedAt:     pkg.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *PackageHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid package ID", http.StatusBadRequest)
		return
	}

	status := r.URL.Query().Get("status")
	if status == "" {
		status = "active"
	}

	pkg, err := h.packageSvc.UpdateStatus(uint(id), status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := PackageResponse{
		ID:            pkg.ID,
		Name:          pkg.Name,
		Description:   pkg.Description,
		Price:         pkg.Price,
		MaxWeight:     pkg.MaxWeight,
		MaxDimensions: pkg.MaxDimensions,
		ImageURL:      pkg.ImageURL,
		Status:        pkg.Status,
		CreatedAt:     pkg.CreatedAt.String(),
		UpdatedAt:     pkg.UpdatedAt.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
