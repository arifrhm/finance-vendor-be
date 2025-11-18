package config

import (
	"os"
)

type Config struct {
	MongoURI    string
	MongoDBName string
	AppPort     string
}

func Load() *Config {
	return &Config{
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName: getEnv("MONGO_DB_NAME", "vendor_db"),
		AppPort:     getEnv("APP_PORT", "3000"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
