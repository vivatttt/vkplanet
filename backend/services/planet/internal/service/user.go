package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"planet/internal/domain"
	"planet/internal/repository"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo     *repository.UserRepository
	donationRepo *repository.DonationRepository
	levelService *LevelService
}

func NewUserService(userRepo *repository.UserRepository, donationRepo *repository.DonationRepository, levelService *LevelService) *UserService {
	return &UserService{
		userRepo:     userRepo,
		donationRepo: donationRepo,
		levelService: levelService,
	}
}

func (s *UserService) CreateUser() (*domain.User, error) {
	identifier := s.generateUserIdentifier()

	user := &domain.User{
		ID:             uuid.New().String(),
		Identifier:     identifier,
		PersonalPoints: 0,
		CharityPoints:  0,
		PlasticCount:   0,
		AluminiumCount: 0,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserProfile(userID string) (*domain.UserProfileResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &domain.UserProfileResponse{
		ID:             user.ID,
		Identifier:     user.Identifier,
		PersonalPoints: user.PersonalPoints,
		CharityPoints:  user.CharityPoints,
		PlasticCount:   user.PlasticCount,
		AluminiumCount: user.AluminiumCount,
		CreatedAt:      user.CreatedAt,
	}, nil
}

func (s *UserService) GetOrCreateUser(userID string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err == nil {
		return user, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	identifier := s.generateUserIdentifier()
	user = &domain.User{
		ID:             userID,
		Identifier:     identifier,
		PersonalPoints: 0,
		CharityPoints:  0,
		PlasticCount:   0,
		AluminiumCount: 0,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *UserService) generateUserIdentifier() string {
	letters := s.generateRandomLetters(4)
	digits := s.generateRandomDigits(6)
	return fmt.Sprintf("%s-%s", letters, digits)
}

func (s *UserService) generateRandomLetters(n int) string {
	const letterBytes = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = letterBytes[int(b[i])%len(letterBytes)]
	}
	return string(b)
}

func (s *UserService) generateRandomDigits(n int) string {
	bytes := make([]byte, (n+1)/2)
	rand.Read(bytes)
	result := hex.EncodeToString(bytes)
	return strings.ToUpper(result[:n])
}

func (s *UserService) GetExtendedUserProfile(userID string) (*domain.ExtendedUserProfileResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	totalItems := user.PlasticCount + user.AluminiumCount
	ecoLevel := s.levelService.GetEcoLevelInfo(totalItems)
	
	totalDonated, donationCount, fundsCount, err := s.donationRepo.GetTotalByUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get donation stats: %w", err)
	}
	
	charityLevel := s.levelService.GetCharityLevelInfo(totalDonated)
	
	rank, totalUsers, err := s.userRepo.GetUserRank(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user rank: %w", err)
	}
	
	return &domain.ExtendedUserProfileResponse{
		ID:             user.ID,
		Identifier:     user.Identifier,
		PersonalPoints: user.PersonalPoints,
		CharityPoints:  user.CharityPoints,
		PlasticCount:   user.PlasticCount,
		AluminiumCount: user.AluminiumCount,
		CreatedAt:      user.CreatedAt,
		EcoLevel:       ecoLevel,
		CharityLevel:   charityLevel,
		Rank: domain.UserRankResponse{
			Rank:       rank,
			TotalUsers: totalUsers,
		},
		DonationStats: domain.UserDonationStatsResponse{
			TotalDonated:  totalDonated,
			DonationCount: donationCount,
			FundsCount:    fundsCount,
		},
	}, nil
}


