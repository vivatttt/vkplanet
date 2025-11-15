package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	VKStub      VKStubConfig
	EcoServices EcoServicesConfig
	Points      PointsConfig
	Bot         BotConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type DatabaseConfig struct {
	URL             string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

type VKStubConfig struct {
	URL string
}

type EcoServicesConfig struct {
	URL string
}

type PointsConfig struct {
	PlasticPointsPerItem  int64
	AluminiumPointsPerItem int64
	VKCharityMultiplier   int64
}

func Load() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
		},
		Database: DatabaseConfig{
			URL:             getEnv("DATABASE_URL", "postgresql://planet_user:planet_password@localhost:5432/planet_db?sslmode=disable"),
			MaxIdleConns:    getEnvAsInt("DATABASE_MAX_IDLE_CONNS", 10),
			MaxOpenConns:    getEnvAsInt("DATABASE_MAX_OPEN_CONNS", 100),
			ConnMaxLifetime: time.Duration(getEnvAsInt("DATABASE_CONN_MAX_LIFETIME", 3600)) * time.Second,
		},
		VKStub: VKStubConfig{
			URL: getEnv("VK_STUB_URL", "http://localhost:8000"),
		},
		EcoServices: EcoServicesConfig{
			URL: getEnv("ECOSERVICES_URL", "http://localhost:8002"),
		},
		Points: PointsConfig{
			PlasticPointsPerItem:   getEnvAsInt64("PLASTIC_POINTS_PER_ITEM", 10),
			AluminiumPointsPerItem: getEnvAsInt64("ALUMINIUM_POINTS_PER_ITEM", 15),
			VKCharityMultiplier:    getEnvAsInt64("VK_CHARITY_MULTIPLIER", 2),
		},
		Bot: BotConfig{
			Name:       getEnv("MAX_BOT_NAME", "vk_planet_bot"),
			Token:      getEnv("MAX_BOT_TOKEN", ""),
			MiniAppURL: getEnv("MAX_MINI_APP_URL", ""),
		},
	}, nil
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	valueStr := getEnv(key, "")
	if value, err := strconv.ParseInt(valueStr, 10, 64); err == nil {
		return value
	}
	return defaultValue
}


