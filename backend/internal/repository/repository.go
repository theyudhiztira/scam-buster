package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/scam-buster/backend/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	GetScanResultByHash(ctx context.Context, urlHash string) (*models.ScanResult, error)
	CreateScanResult(ctx context.Context, result *models.ScanResult) error
	UpdateScanResult(ctx context.Context, result *models.ScanResult) error
	IncrementScanCount(ctx context.Context, urlHash string) error
	GetAllValidInstitutions(ctx context.Context) ([]models.ValidInstitution, error)
	GetValidInstitutionByID(ctx context.Context, id uuid.UUID) (*models.ValidInstitution, error)
	IsCacheValid(ctx context.Context, urlHash string, ttlHours int) (bool, error)
}

type postgresRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetScanResultByHash(ctx context.Context, urlHash string) (*models.ScanResult, error) {
	var result models.ScanResult
	err := r.db.WithContext(ctx).Where("url_hash = ?", urlHash).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *postgresRepository) CreateScanResult(ctx context.Context, result *models.ScanResult) error {
	if result.ID == uuid.Nil {
		result.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(result).Error
}

func (r *postgresRepository) UpdateScanResult(ctx context.Context, result *models.ScanResult) error {
	return r.db.WithContext(ctx).Save(result).Error
}

func (r *postgresRepository) IncrementScanCount(ctx context.Context, urlHash string) error {
	return r.db.WithContext(ctx).
		Model(&models.ScanResult{}).
		Where("url_hash = ?", urlHash).
		UpdateColumn("scan_count", gorm.Expr("scan_count + ?", 1)).
		Error
}

func (r *postgresRepository) GetAllValidInstitutions(ctx context.Context) ([]models.ValidInstitution, error) {
	var institutions []models.ValidInstitution
	err := r.db.WithContext(ctx).Find(&institutions).Error
	return institutions, err
}

func (r *postgresRepository) GetValidInstitutionByID(ctx context.Context, id uuid.UUID) (*models.ValidInstitution, error) {
	var institution models.ValidInstitution
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&institution).Error
	if err != nil {
		return nil, err
	}
	return &institution, nil
}

func (r *postgresRepository) IsCacheValid(ctx context.Context, urlHash string, ttlHours int) (bool, error) {
	var result models.ScanResult
	err := r.db.WithContext(ctx).
		Where("url_hash = ? AND updated_at > ?", urlHash, time.Now().Add(-time.Duration(ttlHours)*time.Hour)).
		First(&result).
		Error

	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
