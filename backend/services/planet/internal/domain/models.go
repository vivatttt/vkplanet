package domain

import (
	"time"
)

type User struct {
	ID              string    `gorm:"primaryKey;type:varchar(255)" json:"id"`
	Identifier      string    `gorm:"uniqueIndex;type:varchar(11);not null" json:"identifier"`
	PersonalPoints  int64     `gorm:"not null;default:0" json:"personal_points"`
	CharityPoints   int64     `gorm:"not null;default:0" json:"charity_points"`
	PlasticCount    int64     `gorm:"not null;default:0" json:"plastic_count"`
	AluminiumCount  int64     `gorm:"not null;default:0" json:"aluminium_count"`
	CreatedAt       time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null" json:"updated_at"`
}

type TransactionType string

const (
	TransactionTypeQRScan      TransactionType = "qr_scan"
	TransactionTypeDonation    TransactionType = "donation"
	TransactionTypePurchase    TransactionType = "purchase"
	TransactionTypeTopUp       TransactionType = "top_up"
	TransactionTypeVKBonus     TransactionType = "vk_bonus"
)

type BalanceType string

const (
	BalanceTypePersonal BalanceType = "personal"
	BalanceTypeCharity  BalanceType = "charity"
)

type Transaction struct {
	ID          string          `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID      string          `gorm:"type:varchar(255);not null;index" json:"user_id"`
	Type        TransactionType `gorm:"type:varchar(50);not null" json:"type"`
	BalanceType BalanceType     `gorm:"type:varchar(50);not null" json:"balance_type"`
	Amount      int64           `gorm:"not null" json:"amount"`
	Description string          `gorm:"type:text" json:"description"`
	Metadata    string          `gorm:"type:jsonb" json:"metadata"`
	CreatedAt   time.Time       `gorm:"not null" json:"created_at"`
	User        *User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type QRScanSession struct {
	ID             string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID         string    `gorm:"type:varchar(255);not null;index" json:"user_id"`
	SessionGuid    string    `gorm:"uniqueIndex;type:varchar(255);not null" json:"session_guid"`
	MachineID      int64     `gorm:"not null" json:"machine_id"`
	PlasticCount   int64     `gorm:"not null;default:0" json:"plastic_count"`
	AluminiumCount int64     `gorm:"not null;default:0" json:"aluminium_count"`
	PointsAwarded  int64     `gorm:"not null" json:"points_awarded"`
	Processed      bool      `gorm:"not null;default:false;index" json:"processed"`
	CreatedAt      time.Time `gorm:"not null" json:"created_at"`
	User           *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Donation struct {
	ID              string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID          string    `gorm:"type:varchar(255);not null;index" json:"user_id"`
	FundID          string    `gorm:"type:varchar(255);not null;index" json:"fund_id"`
	Amount          int64     `gorm:"not null" json:"amount"`
	TransactionID   string    `gorm:"type:uuid;not null" json:"transaction_id"`
	CreatedAt       time.Time `gorm:"not null" json:"created_at"`
	User            *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Purchase struct {
	ID              string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID          string    `gorm:"type:varchar(255);not null;index" json:"user_id"`
	ServiceType     string    `gorm:"type:varchar(255);not null" json:"service_type"`
	DurationMonths  int       `gorm:"not null;default:1" json:"duration_months"`
	Amount          int64     `gorm:"not null" json:"amount"`
	TransactionID   string    `gorm:"type:uuid;not null" json:"transaction_id"`
	CreatedAt       time.Time `gorm:"not null" json:"created_at"`
	User            *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type LevelCategory string

const (
	LevelCategoryEcology LevelCategory = "ecology"
	LevelCategoryCharity LevelCategory = "charity"
)

var EcoLevelThresholds = []int64{0, 1, 3, 7, 15, 25, 40, 60, 80, 95, 100}

var CharityLevelThresholds = []int64{0, 10, 50, 150, 400, 1000, 2000, 4000, 6500, 8500, 10000}

var LevelRewards = []int64{0, 10, 20, 30, 50, 70, 100, 150, 200, 300, 500}

var EcoLevelTitles = []string{
	"Новичок",
	"Эколюбитель",
	"Защитник природы",
	"Эко-воин",
	"Эко-герой",
	"Зелёный страж",
	"Эко-лидер",
	"Эко-чемпион",
	"Эко-легенда",
	"Спаситель планеты",
}

var CharityLevelTitles = []string{
	"Доброволец",
	"Благотворитель",
	"Помощник",
	"Меценат",
	"Филантроп",
	"Опора общества",
	"Герой добра",
	"Ангел-хранитель",
	"Легенда милосердия",
	"Символ надежды",
}


