package config

import (
	"log"
	"os"
)

type Config struct {
	DBUser     string
	DBHost     string
	DBName     string
	DBPassword string
	DBPort     string
	DataPath   string
	JWTSecret  string
}

var AppConfig Config

func Init() {
	AppConfig = Config{
		DBUser:     getEnv("DB_USER", "postgres"),
		DBHost:     getEnv("DB_HOST", "vps-7154040e.vps.ovh.net"),
		DBName:     getEnv("DB_NAME", "myedisac"),
		DBPassword: os.Getenv("DB_PASSWORD"), // pas de valeur par défaut : secret obligatoire
		DBPort:     getEnv("DB_PORT", "5432"),
		DataPath:   getEnv("DATA_PATH", "./data/"),
		JWTSecret:  os.Getenv("JWT_SECRET"), // même valeur que JWT_SECRET d'etlEdisac
	}
	if AppConfig.DBPassword == "" {
		log.Fatal("DB_PASSWORD absent (fichier .env ou env)")
	}
	if len(AppConfig.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET absent ou trop court (32 caractères minimum, même valeur qu'etlEdisac)")
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
