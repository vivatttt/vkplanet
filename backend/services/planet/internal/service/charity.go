package service

import (
	"fmt"
	"planet/internal/client"
	"planet/internal/domain"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type CharityService struct {
	vkClient     *client.VKStubClient
	userRepo     *repository.UserRepository
	donationRepo *repository.DonationRepository
	txRepo       *repository.TransactionRepository
	levelService *LevelService
	db           *gorm.DB
}

func NewCharityService(
	vkClient *client.VKStubClient,
	userRepo *repository.UserRepository,
	donationRepo *repository.DonationRepository,
	txRepo *repository.TransactionRepository,
	levelService *LevelService,
	db *gorm.DB,
) *CharityService {
	return &CharityService{
		vkClient:     vkClient,
		userRepo:     userRepo,
		donationRepo: donationRepo,
		txRepo:       txRepo,
		levelService: levelService,
		db:           db,
	}
}

func (s *CharityService) GetFunds(category, status *string, limit, offset int) (*domain.CharityFundsListResponse, error) {
	return s.vkClient.GetFunds(category, status, limit, offset)
}

func (s *CharityService) GetFund(fundID string) (*domain.CharityFund, error) {
	return s.vkClient.GetFund(fundID)
}

func (s *CharityService) Donate(userID, fundID string, amount int64) (*domain.DonateResponse, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	oldTotalDonated, _, _, err := s.donationRepo.GetTotalByUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get donation stats: %w", err)
	}

	oldLevel := s.levelService.CalculateCharityLevel(oldTotalDonated)

	var transactionID string

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.userRepo.DeductBalance(userID, domain.BalanceTypeCharity, amount); err != nil {
			return fmt.Errorf("insufficient charity balance or user not found")
		}

		vkResp, err := s.vkClient.Donate(fundID, amount)
		if err != nil {
			return fmt.Errorf("failed to process donation with VK: %w", err)
		}

		if !vkResp.Success {
			return fmt.Errorf("VK donation failed: %s", vkResp.Message)
		}

		transaction := &domain.Transaction{
			UserID:      userID,
			Type:        domain.TransactionTypeDonation,
			BalanceType: domain.BalanceTypeCharity,
			Amount:      -amount,
			Description: fmt.Sprintf("Donation to fund %s", fundID),
			Metadata:    fmt.Sprintf(`{"fund_id": "%s"}`, fundID),
		}

		if err := s.txRepo.Create(transaction); err != nil {
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		transactionID = transaction.ID

		donation := &domain.Donation{
			UserID:        userID,
			FundID:        fundID,
			Amount:        amount,
			TransactionID: transaction.ID,
		}

		if err := s.donationRepo.Create(donation); err != nil {
			return fmt.Errorf("failed to create donation record: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	newTotalDonated := oldTotalDonated + amount
	newLevel := s.levelService.CalculateCharityLevel(newTotalDonated)

	if newLevel > oldLevel {
		if err := s.levelService.CheckAndAwardLevelUp(userID, oldLevel, newLevel, domain.LevelCategoryCharity); err != nil {
			return nil, fmt.Errorf("failed to award level up: %w", err)
		}
	}

	return &domain.DonateResponse{
		Success:       true,
		TransactionID: transactionID,
		Message:       "Donation successful",
	}, nil
}

func (s *CharityService) TopUpCharityBalance(userID string, amount int64) (*domain.TopUpResponse, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	var transactionID string
	var newBalance int64

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.userRepo.UpdateBalance(userID, 0, amount); err != nil {
			return fmt.Errorf("failed to update balance: %w", err)
		}

		transaction := &domain.Transaction{
			UserID:      userID,
			Type:        domain.TransactionTypeTopUp,
			BalanceType: domain.BalanceTypeCharity,
			Amount:      amount,
			Description: "Top up charity balance",
			Metadata:    "{}",
		}

		if err := s.txRepo.Create(transaction); err != nil {
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		transactionID = transaction.ID

		user, err := s.userRepo.GetByID(userID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		newBalance = user.CharityPoints

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &domain.TopUpResponse{
		Success:       true,
		TransactionID: transactionID,
		NewBalance:    newBalance,
		Message:       "Top up successful",
	}, nil
}


