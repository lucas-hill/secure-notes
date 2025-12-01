package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort int

	DatabaseHost     string
	DatabasePort     int
	DatabaseName     string
	DatabaseUser     string
	DatabasePassword string

	JWTSecret string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppEnv:  getEnvString("APP_ENV", "dev"),
		AppPort: getEnvInt("APP_PORT", 8080),

		DatabaseHost:     getEnvString("DB_HOST", "localhost"),
		DatabasePort:     getEnvInt("DB_PORT", 5432),
		DatabaseName:     getEnvString("DB_NAME", "secure_notes"),
		DatabaseUser:     getEnvString("DB_USER", "postgres"),
		DatabasePassword: getEnvString("DB_PASSWORD", "postgres"),

		JWTSecret: getEnvString("JWT_SECRET", "super-secure"),
	}
}

func getEnvString(key, fallback string) string {
	value, exists := os.LookupEnv(key)
	if exists {
		return value
	}

	return fallback
}

func getEnvInt(key string, fallback int) int {
	value, exists := os.LookupEnv(key)

	if !exists {
		return fallback
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return result
}
