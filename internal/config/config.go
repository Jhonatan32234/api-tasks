package config

import (
    "os"
    "strconv"
    "github.com/joho/godotenv"
)

type Config struct {
    ServerPort        string
    DBHost           string
    DBPort           string
    DBUser           string
    DBPassword       string
    DBName           string
    JWTSecret        string
    JWTExpirationHours int
}

func Load() (*Config, error) {
    // Cargar .env si existe (no es crítico si falla)
    godotenv.Load()

    expirationHours, _ := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))

    return &Config{
        ServerPort:        getEnv("SERVER_PORT", "8080"),
        DBHost:           getEnv("DB_HOST", "localhost"),
        DBPort:           getEnv("DB_PORT", "3306"),
        DBUser:           getEnv("DB_USER", "root"),
        DBPassword:       getEnv("DB_PASSWORD", "rootpassword"),
        DBName:           getEnv("DB_NAME", "task_manager"),
        JWTSecret:        getEnv("JWT_SECRET", "default-secret-change-in-production"),
        JWTExpirationHours: expirationHours,
    }, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}