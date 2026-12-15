package config

import (
	"os"

	"github.com/joho/godotenv"
)

func init() { _ = godotenv.Load(".env") }

func Config(key string) string { return os.Getenv(key) }
