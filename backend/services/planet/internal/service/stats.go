package service

import (
	"fmt"
	"planet/internal/domain"
	"planet/internal/repository"
)

type StatsService struct {
	userRepo     *repository.UserRepository
	txRepo       *repository.TransactionRepository
	donationRepo *repository.DonationRepository
}

func NewStatsService(
	userRepo *repository.UserRepository,
	txRepo *repository.TransactionRepository,
	donationRepo *repository.DonationRepository,
) *StatsService {
	return &StatsService{
		userRepo:     userRepo,
		txRepo:       txRepo,
		donationRepo: donationRepo,
	}
}

func (s *StatsService) GetGlobalStats() (*domain.GlobalStatsResponse, error) {
	totalUsers, err := s.userRepo.GetTotalCount()
	if err != nil {
		return nil, fmt.Errorf("failed to get total users: %w", err)
	}

	stats, err := s.userRepo.GetGlobalStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get global stats: %w", err)
	}

	totalPointsIssued, err := s.txRepo.GetTotalPointsIssued()
	if err != nil {
		return nil, fmt.Errorf("failed to get total points issued: %w", err)
	}

	totalDonations, err := s.donationRepo.GetTotalCount()
	if err != nil {
		return nil, fmt.Errorf("failed to get total donations: %w", err)
	}

	totalDonationsAmount, err := s.donationRepo.GetTotalAmount()
	if err != nil {
		return nil, fmt.Errorf("failed to get total donations amount: %w", err)
	}

	return &domain.GlobalStatsResponse{
		TotalUsers:           totalUsers,
		TotalPlasticCount:    stats["total_plastic"],
		TotalAluminiumCount:  stats["total_aluminium"],
		TotalPointsIssued:    totalPointsIssued,
		TotalDonations:       totalDonations,
		TotalDonationsAmount: totalDonationsAmount,
	}, nil
}


