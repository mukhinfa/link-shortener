package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Db   DbConfig
	Auth AuthConfig
}

type DbConfig struct {
	DSN string `env:"DB_DSN"`
}

type AuthConfig struct {
	Secret string `env:"TOKEN"`
}

func LoadConfig() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Printf("no config file found")
	}

	return &Config{
		Db: DbConfig{
			DSN: os.Getenv("DB_DSN"),
		},
		Auth: AuthConfig{
			Secret: os.Getenv("SECRET"),
		},
	}
}
