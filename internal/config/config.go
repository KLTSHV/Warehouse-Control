package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	Port        string
	Debug       bool
	JWTSecret   string
}

func MustLoad() Config {
	cfg := Config{
		Port:  getenv("PORT", "8080"),
		Debug: getenvBool("DEBUG", true),
	}

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	cfg.JWTSecret = os.Getenv("JWT_SECRET")
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	return cfg
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Fatalf("env %s must be bool: %v", key, err)
	}
	return b
}
