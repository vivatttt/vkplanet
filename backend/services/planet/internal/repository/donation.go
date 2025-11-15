package repository

import (
	"planet/internal/domain"
	"time"

	"gorm.io/gorm"
)

type DonationRepository struct {
	db *gorm.DB
}

func NewDonationRepository(db *gorm.DB) *DonationRepository {
	return &DonationRepository{db: db}
}

func (r *DonationRepository) Create(donation *domain.Donation) error {
	donation.CreatedAt = time.Now()
	return r.db.Create(donation).Error
}

func (r *DonationRepository) GetByUserID(userID string, limit, offset int) ([]domain.Donation, error) {
	var donations []domain.Donation
	err := r.db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&donations).Error
	return donations, err
}

func (r *DonationRepository) GetTotalCount() (int64, error) {
	var count int64
	err := r.db.Model(&domain.Donation{}).Count(&count).Error
	return count, err
}

func (r *DonationRepository) GetTotalAmount() (int64, error) {
	var total int64
	err := r.db.Model(&domain.Donation{}).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

func (r *DonationRepository) GetTotalByUser(userID string) (int64, int64, int64, error) {
	var totalAmount int64
	var count int64
	var fundsCount int64
	
	err := r.db.Model(&domain.Donation{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	if err != nil {
		return 0, 0, 0, err
	}
	
	err = r.db.Model(&domain.Donation{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalAmount).Error
	if err != nil {
		return 0, 0, 0, err
	}
	
	err = r.db.Model(&domain.Donation{}).
		Where("user_id = ?", userID).
		Distinct("fund_id").
		Count(&fundsCount).Error
	
	return totalAmount, count, fundsCount, err
}


