package service

import (
	"fmt"
	"planet/internal/client"
	"planet/internal/domain"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type PurchaseService struct {
	vkClient     *client.VKStubClient
	userRepo     *repository.UserRepository
	purchaseRepo *repository.PurchaseRepository
	txRepo       *repository.TransactionRepository
	db           *gorm.DB
}

func NewPurchaseService(
	vkClient *client.VKStubClient,
	userRepo *repository.UserRepository,
	purchaseRepo *repository.PurchaseRepository,
	txRepo *repository.TransactionRepository,
	db *gorm.DB,
) *PurchaseService {
	return &PurchaseService{
		vkClient:     vkClient,
		userRepo:     userRepo,
		purchaseRepo: purchaseRepo,
		txRepo:       txRepo,
		db:           db,
	}
}

func (s *PurchaseService) PurchaseSubscription(userID, serviceType string, durationMonths int, amount int64) (*domain.PurchaseResponse, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	if durationMonths <= 0 {
		return nil, fmt.Errorf("duration must be greater than 0")
	}

	var transactionID string

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.userRepo.DeductBalance(userID, domain.BalanceTypePersonal, amount); err != nil {
			return fmt.Errorf("insufficient personal balance or user not found")
		}

		vkResp, err := s.vkClient.PurchaseSubscription(serviceType, durationMonths)
		if err != nil {
			return fmt.Errorf("failed to process purchase with VK: %w", err)
		}

		if !vkResp.Success {
			return fmt.Errorf("VK purchase failed: %s", vkResp.Message)
		}

		transaction := &domain.Transaction{
			UserID:      userID,
			Type:        domain.TransactionTypePurchase,
			BalanceType: domain.BalanceTypePersonal,
			Amount:      -amount,
			Description: fmt.Sprintf("Purchase: %s (%d months)", serviceType, durationMonths),
			Metadata:    fmt.Sprintf(`{"service_type": "%s", "duration_months": %d}`, serviceType, durationMonths),
		}

		if err := s.txRepo.Create(transaction); err != nil {
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		transactionID = transaction.ID

		purchase := &domain.Purchase{
			UserID:         userID,
			ServiceType:    serviceType,
			DurationMonths: durationMonths,
			Amount:         amount,
			TransactionID:  transaction.ID,
		}

		if err := s.purchaseRepo.Create(purchase); err != nil {
			return fmt.Errorf("failed to create purchase record: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &domain.PurchaseResponse{
		Success:       true,
		TransactionID: transactionID,
		Message:       "Purchase successful",
	}, nil
}


