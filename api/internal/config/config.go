// Package config lê as configurações da aplicação das variáveis de ambiente.
package config

import (
	"log/slog"
	"os"
)

type Config struct {
	Port             string
	LogLevel         slog.Level
	TableName        string
	DynamoDBEndpoint string // vazio = endereço real da AWS
}

func Load() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		LogLevel:         parseLogLevel(getEnv("LOG_LEVEL", "INFO")),
		TableName:        getEnv("TABLE_NAME", "usage-events"),
		DynamoDBEndpoint: os.Getenv("DYNAMODB_ENDPOINT"),
	}
}

func getEnv(name, defaultValue string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return defaultValue
}

// parseLogLevel aceita DEBUG, INFO, WARN e ERROR. Valor desconhecido vira INFO.
func parseLogLevel(value string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return slog.LevelInfo
	}
	return level
}
