package repository

import (
	"fmt"
	"planet/internal/domain"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *domain.User) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByID(id string) (*domain.User, error) {
	var user domain.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByIdentifier(identifier string) (*domain.User, error) {
	var user domain.User
	if err := r.db.Where("identifier = ?", identifier).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(user *domain.User) error {
	user.UpdatedAt = time.Now()
	return r.db.Save(user).Error
}

func (r *UserRepository) UpdateBalance(userID string, personalPoints, charityPoints int64) error {
	return r.db.Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"personal_points": gorm.Expr("personal_points + ?", personalPoints),
			"charity_points":  gorm.Expr("charity_points + ?", charityPoints),
			"updated_at":      time.Now(),
		}).Error
}

func (r *UserRepository) UpdateRecyclingStats(userID string, plasticCount, aluminiumCount int64) error {
	return r.db.Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"plastic_count":   gorm.Expr("plastic_count + ?", plasticCount),
			"aluminium_count": gorm.Expr("aluminium_count + ?", aluminiumCount),
			"updated_at":      time.Now(),
		}).Error
}

func (r *UserRepository) GetLeaderboard(limit, offset int) ([]domain.User, error) {
	var users []domain.User
	err := r.db.
		Order("(plastic_count + aluminium_count) DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	return users, err
}

func (r *UserRepository) GetTotalCount() (int64, error) {
	var count int64
	err := r.db.Model(&domain.User{}).Count(&count).Error
	return count, err
}

func (r *UserRepository) GetGlobalStats() (map[string]int64, error) {
	var result struct {
		TotalPlastic   int64
		TotalAluminium int64
	}

	err := r.db.Model(&domain.User{}).
		Select("COALESCE(SUM(plastic_count), 0) as total_plastic, COALESCE(SUM(aluminium_count), 0) as total_aluminium").
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	return map[string]int64{
		"total_plastic":   result.TotalPlastic,
		"total_aluminium": result.TotalAluminium,
	}, nil
}

func (r *UserRepository) DeductBalance(userID string, balanceType domain.BalanceType, amount int64) error {
	var field string
	if balanceType == domain.BalanceTypePersonal {
		field = "personal_points"
	} else {
		field = "charity_points"
	}

	result := r.db.Model(&domain.User{}).
		Where("id = ? AND "+field+" >= ?", userID, amount).
		Update(field, gorm.Expr(field+" - ?", amount))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("insufficient balance or user not found")
	}

	return nil
}

func (r *UserRepository) AddBalance(userID string, balanceType domain.BalanceType, amount int64) error {
	var field string
	if balanceType == domain.BalanceTypePersonal {
		field = "personal_points"
	} else {
		field = "charity_points"
	}

	return r.db.Model(&domain.User{}).
		Where("id = ?", userID).
		Update(field, gorm.Expr(field+" + ?", amount)).Error
}

func (r *UserRepository) GetUserRank(userID string) (int, int64, error) {
	user, err := r.GetByID(userID)
	if err != nil {
		return 0, 0, err
	}
	
	totalItems := user.PlasticCount + user.AluminiumCount
	
	var rank int64
	err = r.db.Model(&domain.User{}).
		Where("(plastic_count + aluminium_count) > ?", totalItems).
		Count(&rank).Error
	if err != nil {
		return 0, 0, err
	}
	
	var totalUsers int64
	err = r.db.Model(&domain.User{}).Count(&totalUsers).Error
	if err != nil {
		return 0, 0, err
	}
	
	return int(rank) + 1, totalUsers, nil
}


