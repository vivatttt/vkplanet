package service

import (
	"fmt"
	"planet/internal/domain"
	"planet/internal/repository"
)

type LeaderboardService struct {
	userRepo *repository.UserRepository
}

func NewLeaderboardService(userRepo *repository.UserRepository) *LeaderboardService {
	return &LeaderboardService{
		userRepo: userRepo,
	}
}

func (s *LeaderboardService) GetLeaderboard(limit, offset int) (*domain.LeaderboardResponse, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.userRepo.GetLeaderboard(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get leaderboard: %w", err)
	}

	entries := make([]domain.LeaderboardEntry, len(users))
	for i, user := range users {
		entries[i] = domain.LeaderboardEntry{
			Rank:           offset + i + 1,
			UserIdentifier: user.Identifier,
			TotalItems:     user.PlasticCount + user.AluminiumCount,
			PlasticCount:   user.PlasticCount,
			AluminiumCount: user.AluminiumCount,
		}
	}

	return &domain.LeaderboardResponse{
		Entries: entries,
		Limit:   limit,
		Offset:  offset,
	}, nil
}


