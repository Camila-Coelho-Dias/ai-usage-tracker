package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/data"
	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/service"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))

	// Região e credenciais vêm das variáveis AWS_*, lidas pelo próprio SDK.
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Error("falha ao carregar configuração da AWS", "error", err)
		os.Exit(1)
	}
	client := dynamodb.NewFromConfig(awsCfg, func(options *dynamodb.Options) {
		if cfg.DynamoDBEndpoint != "" {
			options.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
		}
	})

	// Injeção de dependências manual: repositório -> service -> handler.
	repository := data.NewEventRepository(client, cfg.TableName)
	eventService := service.New(repository, time.Now)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.New(eventService, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("API iniciada", "port", cfg.Port, "table", cfg.TableName)
	if err := server.ListenAndServe(); err != nil {
		logger.Error("servidor encerrado", "error", err)
		os.Exit(1)
	}
}
