package repository

import (
	"planet/internal/domain"
	"time"

	"gorm.io/gorm"
)

type PurchaseRepository struct {
	db *gorm.DB
}

func NewPurchaseRepository(db *gorm.DB) *PurchaseRepository {
	return &PurchaseRepository{db: db}
}

func (r *PurchaseRepository) Create(purchase *domain.Purchase) error {
	purchase.CreatedAt = time.Now()
	return r.db.Create(purchase).Error
}

func (r *PurchaseRepository) GetByUserID(userID string, limit, offset int) ([]domain.Purchase, error) {
	var purchases []domain.Purchase
	err := r.db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&purchases).Error
	return purchases, err
}


