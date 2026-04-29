package config

import (
	"fmt"
	"os"
	"time"
)

type postgres struct {
	Host     string
	Port     string
	Username string
	Password string
	Name     string
	SslMode  string
}

type serverConfig struct {
	Host string
	Port string
}

type Config struct {
	postgres *postgres
	server   *serverConfig
}

func LoadConfig() (*Config, error) {
	c := Config{
		postgres: &postgres{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Username: getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASS", "postgres"),
			Name:     getEnv("DB_NAME", "comment-db"),
			SslMode:  getEnv("DB_SSLMODE", "disable"),
		},
		server: &serverConfig{
			Host: getEnv("SERVER_HOST", "localhost"),
			Port: getEnv("SERVER_PORT", "8080"),
		},
	}
	return &c, nil
}

func (c Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=%s",
		c.postgres.Host,
		c.postgres.Username,
		c.postgres.Password,
		c.postgres.Name,
		c.postgres.SslMode,
	)
}

func (c Config) ServerAddr() string {
	return fmt.Sprintf("%s:%s", c.server.Host, c.server.Port)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func (c Config) ShutdownTimeout() time.Duration {
	return 25 * time.Second
}
