package service

import (
	"fmt"
	"planet/internal/domain"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type LevelService struct {
	userRepo *repository.UserRepository
	txRepo   *repository.TransactionRepository
	db       *gorm.DB
}

func NewLevelService(userRepo *repository.UserRepository, txRepo *repository.TransactionRepository, db *gorm.DB) *LevelService {
	return &LevelService{
		userRepo: userRepo,
		txRepo:   txRepo,
		db:       db,
	}
}

func (s *LevelService) CalculateEcoLevel(itemsCount int64) int {
	return calculateLevel(itemsCount, domain.EcoLevelThresholds)
}

func (s *LevelService) CalculateCharityLevel(donatedPoints int64) int {
	return calculateLevel(donatedPoints, domain.CharityLevelThresholds)
}

func calculateLevel(value int64, thresholds []int64) int {
	level := 0
	for i := len(thresholds) - 1; i >= 0; i-- {
		if value >= thresholds[i] {
			level = i
			break
		}
	}
	return level
}

func (s *LevelService) GetLevelProgress(currentValue int64, thresholds []int64) (level int, progress int, nextThreshold int64) {
	level = calculateLevel(currentValue, thresholds)
	
	if level >= len(thresholds)-1 {
		return level, 100, thresholds[len(thresholds)-1]
	}
	
	currentThreshold := thresholds[level]
	nextThreshold = thresholds[level+1]
	
	if nextThreshold == currentThreshold {
		return level, 100, nextThreshold
	}
	
	progress = int(float64(currentValue-currentThreshold) / float64(nextThreshold-currentThreshold) * 100)
	if progress > 100 {
		progress = 100
	}
	if progress < 0 {
		progress = 0
	}
	
	return level, progress, nextThreshold
}

func (s *LevelService) GetLevelReward(level int) int64 {
	if level < 0 || level >= len(domain.LevelRewards) {
		return 0
	}
	return domain.LevelRewards[level]
}

func (s *LevelService) GetLevelTitle(level int, category domain.LevelCategory) string {
	var titles []string
	if category == domain.LevelCategoryEcology {
		titles = domain.EcoLevelTitles
	} else {
		titles = domain.CharityLevelTitles
	}
	
	if level < 0 || level >= len(titles) {
		return "Неизвестный"
	}
	return titles[level]
}

func (s *LevelService) GetEcoLevelInfo(itemsCount int64) domain.UserLevelInfo {
	level, progress, nextThreshold := s.GetLevelProgress(itemsCount, domain.EcoLevelThresholds)
	
	nextReward := int64(0)
	if level < len(domain.LevelRewards)-1 {
		nextReward = s.GetLevelReward(level + 1)
	}
	
	return domain.UserLevelInfo{
		Level:         level,
		CurrentValue:  itemsCount,
		NextThreshold: nextThreshold,
		Progress:      progress,
		Title:         s.GetLevelTitle(level, domain.LevelCategoryEcology),
		NextReward:    nextReward,
	}
}

func (s *LevelService) GetCharityLevelInfo(donatedPoints int64) domain.UserLevelInfo {
	level, progress, nextThreshold := s.GetLevelProgress(donatedPoints, domain.CharityLevelThresholds)
	
	nextReward := int64(0)
	if level < len(domain.LevelRewards)-1 {
		nextReward = s.GetLevelReward(level + 1)
	}
	
	return domain.UserLevelInfo{
		Level:         level,
		CurrentValue:  donatedPoints,
		NextThreshold: nextThreshold,
		Progress:      progress,
		Title:         s.GetLevelTitle(level, domain.LevelCategoryCharity),
		NextReward:    nextReward,
	}
}

func (s *LevelService) CheckAndAwardLevelUp(userID string, oldLevel, newLevel int, category domain.LevelCategory) error {
	if newLevel <= oldLevel {
		return nil
	}
	
	for level := oldLevel + 1; level <= newLevel; level++ {
		reward := s.GetLevelReward(level)
		if reward == 0 {
			continue
		}
		
		if err := s.awardLevelReward(userID, level, reward, category); err != nil {
			return fmt.Errorf("failed to award level %d reward: %w", level, err)
		}
	}
	
	return nil
}

func (s *LevelService) awardLevelReward(userID string, level int, reward int64, category domain.LevelCategory) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		categoryStr := string(category)
		description := fmt.Sprintf("Награда за достижение уровня %d (%s)", level, categoryStr)
		metadata := fmt.Sprintf("{\"level\":%d,\"category\":\"%s\"}", level, categoryStr)
		
		if category == domain.LevelCategoryEcology {
			if err := s.userRepo.AddBalance(userID, domain.BalanceTypePersonal, reward); err != nil {
				return err
			}
			
			personalTx := &domain.Transaction{
				UserID:      userID,
				Type:        domain.TransactionTypeVKBonus,
				BalanceType: domain.BalanceTypePersonal,
				Amount:      reward,
				Description: description,
				Metadata:    metadata,
			}
			if err := s.txRepo.Create(personalTx); err != nil {
				return err
			}
		} else if category == domain.LevelCategoryCharity {
			if err := s.userRepo.AddBalance(userID, domain.BalanceTypeCharity, reward); err != nil {
				return err
			}
			
			charityTx := &domain.Transaction{
				UserID:      userID,
				Type:        domain.TransactionTypeVKBonus,
				BalanceType: domain.BalanceTypeCharity,
				Amount:      reward,
				Description: description,
				Metadata:    metadata,
			}
			if err := s.txRepo.Create(charityTx); err != nil {
				return err
			}
		}
		
		return nil
	})
}

