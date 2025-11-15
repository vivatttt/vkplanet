package repository

import (
	"planet/internal/domain"
	"time"

	"gorm.io/gorm"
)

type QRScanRepository struct {
	db *gorm.DB
}

func NewQRScanRepository(db *gorm.DB) *QRScanRepository {
	return &QRScanRepository{db: db}
}

func (r *QRScanRepository) Create(session *domain.QRScanSession) error {
	session.CreatedAt = time.Now()
	return r.db.Create(session).Error
}

func (r *QRScanRepository) GetBySessionGuid(sessionGuid string) (*domain.QRScanSession, error) {
	var session domain.QRScanSession
	if err := r.db.Where("session_guid = ?", sessionGuid).First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *QRScanRepository) IsSessionProcessed(sessionGuid string) (bool, error) {
	var session domain.QRScanSession
	err := r.db.Where("session_guid = ? AND processed = true", sessionGuid).First(&session).Error
	if err == gorm.ErrRecordNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *QRScanRepository) MarkAsProcessed(sessionGuid string) error {
	return r.db.Model(&domain.QRScanSession{}).
		Where("session_guid = ?", sessionGuid).
		Update("processed", true).Error
}


