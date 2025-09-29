// Package config provides configuration management for remittance platforms
package config

import (
	"fmt"
	"os"
	"strconv"
)

// RemittanceConfig holds configuration for a remittance platform
type RemittanceConfig struct {
	// Network Configuration
	BlockchainNetwork string `json:"blockchain_network"`
	IsTestnet        bool   `json:"is_testnet"`

	// Service Configuration
	ServiceName    string `json:"service_name"`
	ServiceVersion string `json:"service_version"`
	Environment    string `json:"environment"`

	// API Configuration
	APIPort        int    `json:"api_port"`
	APIHost        string `json:"api_host"`
	RequestTimeout int    `json:"request_timeout_seconds"`

	// Database Configuration (generic)
	DatabaseURL     string `json:"database_url"`
	DatabaseTimeout int    `json:"database_timeout_seconds"`

	// Logging
	LogLevel string `json:"log_level"`
	LogJSON  bool   `json:"log_json"`
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*RemittanceConfig, error) {
	config := &RemittanceConfig{
		// Defaults
		BlockchainNetwork: getEnvString("BLOCKCHAIN_NETWORK", "stellar"),
		IsTestnet:        getEnvBool("IS_TESTNET", true),
		ServiceName:      getEnvString("SERVICE_NAME", "remittance-platform"),
		ServiceVersion:   getEnvString("SERVICE_VERSION", "1.0.0"),
		Environment:      getEnvString("ENVIRONMENT", "development"),
		APIPort:          getEnvInt("API_PORT", 8080),
		APIHost:          getEnvString("API_HOST", "localhost"),
		RequestTimeout:   getEnvInt("REQUEST_TIMEOUT", 30),
		DatabaseURL:      getEnvString("DATABASE_URL", ""),
		DatabaseTimeout:  getEnvInt("DATABASE_TIMEOUT", 10),
		LogLevel:         getEnvString("LOG_LEVEL", "INFO"),
		LogJSON:          getEnvBool("LOG_JSON", true),
	}

	// Validate required configuration
	if config.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return config, nil
}

// Helper functions for environment variable parsing
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.ParseBool(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

// GetBlockchainConfig returns blockchain-specific configuration
func (c *RemittanceConfig) GetBlockchainConfig() map[string]interface{} {
	return map[string]interface{}{
		"network":    c.BlockchainNetwork,
		"is_testnet": c.IsTestnet,
	}
}

// IsDevelopment returns true if running in development environment
func (c *RemittanceConfig) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production environment
func (c *RemittanceConfig) IsProduction() bool {
	return c.Environment == "production"
}
