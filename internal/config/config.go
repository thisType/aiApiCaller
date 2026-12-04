package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseUrl    string
	Port           string
	JwtSecret      string
	Audience       string
	Issuerer       string
	Gemini_Api_Key string
	ApiModel       string
}

func NewConfig() (*Config, error) {
	// open env file
	err := godotenv.Load(".env")
	if err != nil {
		return nil, err
	}

	var cfg Config = Config{
		DatabaseUrl:    os.Getenv("DATABASE_URL"),
		Port:           os.Getenv("PORT"),
		JwtSecret:      os.Getenv("JWT_SECRET"),
		Audience:       os.Getenv("AUDIENCE"),
		Issuerer:       os.Getenv("ISSUERER"),
		Gemini_Api_Key: os.Getenv("GEMINI_API_KEY"),
		ApiModel:       os.Getenv("API_MODEL"),
	}

	if cfg.DatabaseUrl == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	return &cfg, nil
}
