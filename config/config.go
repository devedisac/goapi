package config

import (
    "os"
)

type Config struct {
    DBUser     string
    DBHost     string
    DBName     string
    DBPassword string
    DBPort     string
    DataPath   string
}

var AppConfig Config

func Init() {
    AppConfig = Config{
        DBUser:     getEnv("DB_USER", "postgres"),
        DBHost:     getEnv("DB_HOST", "vps-7154040e.vps.ovh.net"),
        DBName:     getEnv("DB_NAME", "myedisac"),
        DBPassword: getEnv("DB_PASSWORD", "Nestore/001"),
        DBPort:     getEnv("DB_PORT", "5432"),
        DataPath:   getEnv("DATA_PATH", "./data/"),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}