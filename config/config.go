package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

func LoadConfig() (*Config, error) {
	// Try loading .env but don’t fail if it’s missing
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables from container")
	}

	config := &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}

	if config.DBHost == "" || config.DBUser == "" || config.DBName == "" || config.DBPort == "" {
		return nil, fmt.Errorf("missing required database configuration (DB_HOST/DB_USER/DB_NAME/DB_PORT)")
	}

	return config, nil
}
