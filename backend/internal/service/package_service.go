package service

import (
	"airtitip/internal/repository"
	"errors"
)

type PackageService struct {
	repo *repository.PackageRepository
}

func NewPackageService(repo *repository.PackageRepository) *PackageService {
	return &PackageService{repo: repo}
}

func (s *PackageService) GetPackage(id uint) (*repository.Package, error) {
	pkg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("package not found")
	}
	return pkg, nil
}

func (s *PackageService) ListPackages(activeOnly bool) ([]repository.Package, error) {
	return s.repo.List(activeOnly)
}

func (s *PackageService) CreatePackage(name, description, imageUrl, dimensions string, price, maxWeight float64) (*repository.Package, error) {
	pkg := &repository.Package{
		Name:            name,
		Description:     description,
		Price:           price,
		MaxWeight:       maxWeight,
		MaxDimensions:   dimensions,
		ImageURL:        imageUrl,
		Status:          "active",
	}

	if err := s.repo.Create(pkg); err != nil {
		return nil, errors.New("failed to create package")
	}

	return pkg, nil
}

func (s *PackageService) UpdatePackage(id uint, name, description, imageUrl, dimensions string, price, maxWeight float64) (*repository.Package, error) {
	pkg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("package not found")
	}

	pkg.Name = name
	pkg.Description = description
	pkg.Price = price
	pkg.MaxWeight = maxWeight
	pkg.MaxDimensions = dimensions
	pkg.ImageURL = imageUrl

	if err := s.repo.Update(pkg); err != nil {
		return nil, errors.New("failed to update package")
	}

	return pkg, nil
}

func (s *PackageService) UpdateStatus(id uint, status string) (*repository.Package, error) {
	if status != "active" && status != "inactive" {
		return nil, errors.New("invalid status")
	}

	pkg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("package not found")
	}

	pkg.Status = status

	if err := s.repo.Update(pkg); err != nil {
		return nil, errors.New("failed to update package status")
	}

	return pkg, nil
}

func (s *PackageService) DeletePackage(id uint) error {
	return s.repo.Delete(id)
}
