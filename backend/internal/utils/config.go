package utils

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Scan        ScanConfig
	API         APIConfig
	RateLimiter RateLimiterConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type ScanConfig struct {
	CacheTTLHours int
	MaxRedirects  int
}

type APIConfig struct {
	VirusTotalKey   string
	SafeBrowsingKey string
}

type RateLimiterConfig struct {
	RequestsPerMinute int
}

func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Env:  getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "scambuster"),
			Password: getEnv("DB_PASSWORD", "scambuster_dev_pass"),
			Name:     getEnv("DB_NAME", "scambuster"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Scan: ScanConfig{
			CacheTTLHours: getEnvAsInt("CACHE_TTL_HOURS", 24),
			MaxRedirects:  getEnvAsInt("MAX_REDIRECTS", 10),
		},
		API: APIConfig{
			VirusTotalKey:   getEnv("VIRUSTOTAL_API_KEY", ""),
			SafeBrowsingKey: getEnv("GOOGLE_SAFEBROWSING_API_KEY", ""),
		},
		RateLimiter: RateLimiterConfig{
			RequestsPerMinute: getEnvAsInt("RATE_LIMIT_REQUESTS_PER_MINUTE", 10),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Warning: invalid integer value for %s, using default %d", key, defaultValue)
		return defaultValue
	}

	return value
}
