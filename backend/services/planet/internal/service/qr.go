package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"planet/internal/config"
	"planet/internal/domain"
	"planet/internal/repository"

	"gorm.io/gorm"
)

type QRService struct {
	qrRepo       *repository.QRScanRepository
	userRepo     *repository.UserRepository
	txRepo       *repository.TransactionRepository
	levelService *LevelService
	pointsConfig *config.PointsConfig
	db           *gorm.DB
}

func NewQRService(
	qrRepo *repository.QRScanRepository,
	userRepo *repository.UserRepository,
	txRepo *repository.TransactionRepository,
	levelService *LevelService,
	pointsConfig *config.PointsConfig,
	db *gorm.DB,
) *QRService {
	return &QRService{
		qrRepo:       qrRepo,
		userRepo:     userRepo,
		txRepo:       txRepo,
		levelService: levelService,
		pointsConfig: pointsConfig,
		db:           db,
	}
}

func (s *QRService) ScanQR(userID string, qrCodeBase64 string) (*domain.ScanQRResponse, error) {
	qrData, err := s.decodeQRCode(qrCodeBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid QR code: %w", err)
	}

	processed, err := s.qrRepo.IsSessionProcessed(qrData.SessionGuid)
	if err != nil {
		return nil, fmt.Errorf("failed to check session: %w", err)
	}

	if processed {
		return nil, fmt.Errorf("уже начислили")
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	oldTotalItems := user.PlasticCount + user.AluminiumCount
	oldLevel := s.levelService.CalculateEcoLevel(oldTotalItems)

	personalPoints := s.calculatePoints(qrData.PlasticCount, qrData.AluminiumCount)
	charityPoints := personalPoints

	err = s.db.Transaction(func(tx *gorm.DB) error {
		qrRepoTx := repository.NewQRScanRepository(tx)
		userRepoTx := repository.NewUserRepository(tx)
		txRepoTx := repository.NewTransactionRepository(tx)

		session := &domain.QRScanSession{
			UserID:         userID,
			SessionGuid:    qrData.SessionGuid,
			MachineID:      qrData.MachineID,
			PlasticCount:   qrData.PlasticCount,
			AluminiumCount: qrData.AluminiumCount,
			PointsAwarded:  personalPoints,
			Processed:      true,
		}

		if err := qrRepoTx.Create(session); err != nil {
			return fmt.Errorf("failed to create session: %w", err)
		}

		if err := userRepoTx.UpdateBalance(userID, personalPoints, 0); err != nil {
			return fmt.Errorf("failed to update personal balance: %w", err)
		}

		if err := userRepoTx.UpdateBalance(userID, 0, charityPoints); err != nil {
			return fmt.Errorf("failed to update charity balance: %w", err)
		}

		if err := userRepoTx.UpdateRecyclingStats(userID, qrData.PlasticCount, qrData.AluminiumCount); err != nil {
			return fmt.Errorf("failed to update recycling stats: %w", err)
		}

		personalTx := &domain.Transaction{
			UserID:      userID,
			Type:        domain.TransactionTypeQRScan,
			BalanceType: domain.BalanceTypePersonal,
			Amount:      personalPoints,
			Description: fmt.Sprintf("QR scan: %d plastic, %d aluminium", qrData.PlasticCount, qrData.AluminiumCount),
			Metadata:    fmt.Sprintf(`{"session_guid": "%s", "machine_id": %d}`, qrData.SessionGuid, qrData.MachineID),
		}

		if err := txRepoTx.Create(personalTx); err != nil {
			return fmt.Errorf("failed to create personal transaction: %w", err)
		}

		charityTx := &domain.Transaction{
			UserID:      userID,
			Type:        domain.TransactionTypeVKBonus,
			BalanceType: domain.BalanceTypeCharity,
			Amount:      charityPoints,
			Description: "VK удваивает ваши баллы",
			Metadata:    fmt.Sprintf(`{"session_guid": "%s", "machine_id": %d}`, qrData.SessionGuid, qrData.MachineID),
		}

		if err := txRepoTx.Create(charityTx); err != nil {
			return fmt.Errorf("failed to create charity transaction: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	newTotalItems := oldTotalItems + qrData.PlasticCount + qrData.AluminiumCount
	newLevel := s.levelService.CalculateEcoLevel(newTotalItems)

	if newLevel > oldLevel {
		if err := s.levelService.CheckAndAwardLevelUp(userID, oldLevel, newLevel, domain.LevelCategoryEcology); err != nil {
			return nil, fmt.Errorf("failed to award level up: %w", err)
		}
	}

	return &domain.ScanQRResponse{
		Success:              true,
		PersonalPointsAwarded: personalPoints,
		CharityPointsAwarded:  charityPoints,
		Message:              fmt.Sprintf("VK удваивает ваши баллы и добавляет %d баллов для благотворительности", charityPoints),
	}, nil
}

func (s *QRService) decodeQRCode(qrCodeBase64 string) (*domain.QRCodeData, error) {
	decoded, err := base64.StdEncoding.DecodeString(qrCodeBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	var qrData domain.QRCodeData
	if err := json.Unmarshal(decoded, &qrData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	if qrData.SchemaVersion != 1 {
		return nil, fmt.Errorf("unsupported schema version: %d", qrData.SchemaVersion)
	}

	if qrData.SessionGuid == "" {
		return nil, fmt.Errorf("session_guid is required")
	}

	return &qrData, nil
}

func (s *QRService) calculatePoints(plasticCount, aluminiumCount int64) int64 {
	return plasticCount*s.pointsConfig.PlasticPointsPerItem + 
	       aluminiumCount*s.pointsConfig.AluminiumPointsPerItem
}


