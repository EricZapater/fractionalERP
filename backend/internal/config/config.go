package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Host      string
	Port      string
	User      string
	Password  string
	DBName    string
	ApiPort   string
	JWTSecret string
}

func NewConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	return &Config{
		Host:      os.Getenv("DB_HOST"),
		Port:      os.Getenv("DB_PORT"),
		User:      os.Getenv("DB_USER"),
		Password:  os.Getenv("DB_PASS"),
		DBName:    os.Getenv("DB_NAME"),
		ApiPort:   os.Getenv("API_PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}
}
