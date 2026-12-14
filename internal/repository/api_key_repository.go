package repository

import (
	"context"

	"RouteVaire/internal/models"

	"gorm.io/gorm"
)

type APIKeyRepository struct {
	db *gorm.DB
}

func NewAPIKeyRepository(db *gorm.DB) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

func (r *APIKeyRepository) WithTx(tx *gorm.DB) *APIKeyRepository {
	if tx == nil {
		return r
	}
	return &APIKeyRepository{db: tx}
}

func (r *APIKeyRepository) ExistsByAppAndName(ctx context.Context, applicationID uint, name string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Unscoped().Model(&models.APIKey{}).
		Where("application_id = ? AND LOWER(name) = LOWER(?)", applicationID, name).
		Count(&count).Error
	return count > 0, err
}

func (r *APIKeyRepository) Create(ctx context.Context, apiKey *models.APIKey) error {
	return r.db.WithContext(ctx).Create(apiKey).Error
}
