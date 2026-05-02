package config

import (
	"os"
)

type Config struct {
	Port         string `env:"PORT" envDefault:"8080"`
	DBHost       string `env:"DB_HOST" envDefault:"localhost"`
	DBPort       string `env:"DB_PORT" envDefault:"3306"`
	DBUser       string `env:"DB_USER" envDefault:"root"`
	DBPassword   string `env:"DB_PASSWORD" envDefault:""`
	DBName       string `env:"DB_NAME" envDefault:"airtitip"`
	RedisURL     string `env:"REDIS_URL" envDefault:"localhost:6379"`
	JWTSecret    string `env:"JWT_SECRET" envDefault:"airtitip-secret-key"`
	MidtransURL  string `env:"MIDTRANS_URL" envDefault:"https://api.sandbox.midtrans.com"`
	MidtransKey  string `env:"MIDTRANS_KEY" envDefault:""`
	WASessionDir string `env:"WA_SESSION_DIR" envDefault:"./wa_sessions"`
}

func Load() *Config {
	return &Config{
		Port:         getEnv("PORT", "8080"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "3306"),
		DBUser:       getEnv("DB_USER", "root"),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBName:       getEnv("DB_NAME", "airtitip"),
		RedisURL:     getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:    getEnv("JWT_SECRET", "airtitip-secret-key"),
		MidtransURL:  getEnv("MIDTRANS_URL", "https://api.sandbox.midtrans.com"),
		MidtransKey:  getEnv("MIDTRANS_KEY", ""),
		WASessionDir: getEnv("WA_SESSION_DIR", "./wa_sessions"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
