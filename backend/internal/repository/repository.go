package repository

import (
	"time"

	"github.com/scam-buster/backend/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	GetRecentScan(url string, cutoff time.Time) (*models.ScanResult, error)
	CreateScanResult(result *models.ScanResult) error
	IncrementScanCount(scanID string) error
	GetAllValidInstitutions() ([]models.ValidInstitution, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetRecentScan(url string, cutoff time.Time) (*models.ScanResult, error) {
	var result models.ScanResult
	err := r.db.Where("original_url = ? AND updated_at > ?", url, cutoff).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *repository) CreateScanResult(result *models.ScanResult) error {
	return r.db.Create(result).Error
}

func (r *repository) IncrementScanCount(scanID string) error {
	return r.db.Model(&models.ScanResult{}).
		Where("id = ?", scanID).
		UpdateColumn("scan_count", gorm.Expr("scan_count + ?", 1)).
		Error
}

func (r *repository) GetAllValidInstitutions() ([]models.ValidInstitution, error) {
	var institutions []models.ValidInstitution
	err := r.db.Find(&institutions).Error
	return institutions, err
}
