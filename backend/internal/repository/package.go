package repository

import (
	"time"

	"gorm.io/gorm"
)

type Package struct {
	ID               uint      `gorm:"primaryKey"`
	Name             string    `gorm:"size:255"`
	Description      string    `gorm:"type:text"`
	Price            float64   `gorm:"default:0"`
	MaxWeight        float64   `gorm:"default:0"`        // in kg
	MaxDimensions    string    `gorm:"size:100"`         // "L x W x H cm"
	ImageURL         string    `gorm:"size:500"`
	Status           string    `gorm:"size:50;default:active"` // active, inactive
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type PackageRepository struct {
	db *gorm.DB
}

func NewPackageRepository(db *gorm.DB) *PackageRepository {
	return &PackageRepository{db: db}
}

func (r *PackageRepository) FindByID(id uint) (*Package, error) {
	var packageItem Package
	if err := r.db.Where("id = ?", id).First(&packageItem).Error; err != nil {
		return nil, err
	}
	return &packageItem, nil
}

func (r *PackageRepository) List(activeOnly bool) ([]Package, error) {
	var packages []Package
	query := r.db
	if activeOnly {
		query = query.Where("status = ?", "active")
	}
	if err := query.Find(&packages).Error; err != nil {
		return nil, err
	}
	return packages, nil
}

func (r *PackageRepository) Create(pkg *Package) error {
	return r.db.Create(pkg).Error
}

func (r *PackageRepository) Update(pkg *Package) error {
	return r.db.Save(pkg).Error
}

func (r *PackageRepository) Delete(id uint) error {
	return r.db.Delete(&Package{}, id).Error
}
