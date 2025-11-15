package repository

import (
	"planet/internal/domain"
	"time"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *domain.Transaction) error {
	tx.CreatedAt = time.Now()
	return r.db.Create(tx).Error
}

func (r *TransactionRepository) GetByUserID(userID string, limit, offset int) ([]domain.Transaction, error) {
	var transactions []domain.Transaction
	err := r.db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) GetTotalPointsIssued() (int64, error) {
	var total int64
	err := r.db.Model(&domain.Transaction{}).
		Where("type IN ?", []domain.TransactionType{
			domain.TransactionTypeQRScan,
			domain.TransactionTypeVKBonus,
			domain.TransactionTypeTopUp,
		}).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}


