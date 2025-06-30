package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Milvus MilvusConfig `mapstructure:"milvus"`
	Server ServerConfig `mapstructure:"server"`
	Vector VectorConfig `mapstructure:"vector"`
}

// MilvusConfig holds Milvus connection settings
type MilvusConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Collection string `mapstructure:"collection"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// VectorConfig holds vector processing settings
type VectorConfig struct {
	Dimension int    `mapstructure:"dimension"`
	Model     string `mapstructure:"model"`
}

var AppConfig Config

// Init initializes the configuration
func Init() error {
	// Set default values
	setDefaults()

	// Read config file
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Read environment variables
	viper.AutomaticEnv()

	// Read config file if it exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Unmarshal config
	if err := viper.Unmarshal(&AppConfig); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate config
	if err := validateConfig(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	return nil
}

// setDefaults sets default configuration values
func setDefaults() {
	viper.SetDefault("milvus.host", "localhost")
	viper.SetDefault("milvus.port", 19530)
	viper.SetDefault("milvus.database", "default")
	viper.SetDefault("milvus.collection", "image_vectors")
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("vector.dimension", 512)
	viper.SetDefault("vector.model", "resnet50")
}

// validateConfig validates the configuration
func validateConfig() error {
	if AppConfig.Milvus.Host == "" {
		return fmt.Errorf("milvus host is required")
	}
	if AppConfig.Milvus.Port <= 0 {
		return fmt.Errorf("milvus port must be positive")
	}
	if AppConfig.Vector.Dimension <= 0 {
		return fmt.Errorf("vector dimension must be positive")
	}
	return nil
}

// GetMilvusAddress returns the full Milvus address
func GetMilvusAddress() string {
	return fmt.Sprintf("%s:%d", AppConfig.Milvus.Host, AppConfig.Milvus.Port)
} 