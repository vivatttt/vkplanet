package domain

import "time"

type QRCodeData struct {
	SchemaVersion  int    `json:"schemaVersion"`
	SessionGuid    string `json:"sessionGuid"`
	MachineID      int64  `json:"machineId"`
	PlasticCount   int64  `json:"plasticCount"`
	AluminiumCount int64  `json:"aluminiumCount"`
}

type ScanQRRequest struct {
	QRCodeBase64 string `json:"qr_code_base64" binding:"required"`
}

type ScanQRResponse struct {
	Success              bool   `json:"success"`
	PersonalPointsAwarded int64  `json:"personal_points_awarded"`
	CharityPointsAwarded  int64  `json:"charity_points_awarded"`
	Message              string `json:"message"`
}

type UserProfileResponse struct {
	ID             string    `json:"id"`
	Identifier     string    `json:"identifier"`
	PersonalPoints int64     `json:"personal_points"`
	CharityPoints  int64     `json:"charity_points"`
	PlasticCount   int64     `json:"plastic_count"`
	AluminiumCount int64     `json:"aluminium_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type GlobalStatsResponse struct {
	TotalUsers         int64 `json:"total_users"`
	TotalPlasticCount  int64 `json:"total_plastic_count"`
	TotalAluminiumCount int64 `json:"total_aluminium_count"`
	TotalPointsIssued  int64 `json:"total_points_issued"`
	TotalDonations     int64 `json:"total_donations"`
	TotalDonationsAmount int64 `json:"total_donations_amount"`
}

type LeaderboardEntry struct {
	Rank           int    `json:"rank"`
	UserIdentifier string `json:"user_identifier"`
	TotalItems     int64  `json:"total_items"`
	PlasticCount   int64  `json:"plastic_count"`
	AluminiumCount int64  `json:"aluminium_count"`
}

type LeaderboardResponse struct {
	Entries []LeaderboardEntry `json:"entries"`
	Limit   int                `json:"limit"`
	Offset  int                `json:"offset"`
}

type CharityFund struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	City            string    `json:"city"`
	CollectedAmount int64     `json:"collected_amount"`
	TargetAmount    int64     `json:"target_amount"`
	Category        string    `json:"category"`
	Status          string    `json:"status"`
	DetailURL       string    `json:"detail_url"`
	ImageURL        *string   `json:"image_url"`
	LastUpdated     time.Time `json:"last_updated"`
	CreatedAt       time.Time `json:"created_at"`
}

type CharityFundsListResponse struct {
	Items  []CharityFund `json:"items"`
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}

type DonateRequest struct {
	FundID string `json:"fund_id" binding:"required"`
	Amount int64  `json:"amount" binding:"required,min=1"`
}

type DonateResponse struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id"`
	Message       string `json:"message"`
}

type PurchaseRequest struct {
	ServiceType    string `json:"service_type" binding:"required"`
	DurationMonths int    `json:"duration_months" binding:"required,min=1"`
	Amount         int64  `json:"amount" binding:"required,min=1"`
}

type PurchaseResponse struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id"`
	Message       string `json:"message"`
}

type TopUpRequest struct {
	Amount int64 `json:"amount" binding:"required,min=1"`
}

type TopUpResponse struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id"`
	NewBalance    int64  `json:"new_balance"`
	Message       string `json:"message"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type VKStubDonationRequest struct {
	FundID string `json:"fund_id"`
	Amount int64  `json:"amount"`
}

type VKStubDonationResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type VKStubSubscriptionRequest struct {
	ServiceType    string `json:"service_type"`
	DurationMonths int    `json:"duration_months"`
}

type VKStubSubscriptionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type UserLevelInfo struct {
	Level          int    `json:"level"`
	CurrentValue   int64  `json:"current_value"`
	NextThreshold  int64  `json:"next_threshold"`
	Progress       int    `json:"progress"`
	Title          string `json:"title"`
	NextReward     int64  `json:"next_reward"`
}

type UserRankResponse struct {
	Rank       int   `json:"rank"`
	TotalUsers int64 `json:"total_users"`
}

type UserDonationStatsResponse struct {
	TotalDonated int64 `json:"total_donated"`
	DonationCount int64 `json:"donation_count"`
	FundsCount int64 `json:"funds_count"`
}

type ExtendedUserProfileResponse struct {
	ID             string                    `json:"id"`
	Identifier     string                    `json:"identifier"`
	PersonalPoints int64                     `json:"personal_points"`
	CharityPoints  int64                     `json:"charity_points"`
	PlasticCount   int64                     `json:"plastic_count"`
	AluminiumCount int64                     `json:"aluminium_count"`
	CreatedAt      time.Time                 `json:"created_at"`
	EcoLevel       UserLevelInfo             `json:"eco_level"`
	CharityLevel   UserLevelInfo             `json:"charity_level"`
	Rank           UserRankResponse          `json:"rank"`
	DonationStats  UserDonationStatsResponse `json:"donation_stats"`
}

type Fandomat struct {
	ID      int     `json:"id"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address"`
}

type FandomatsListResponse struct {
	Items []Fandomat `json:"items"`
	Total int        `json:"total"`
}


