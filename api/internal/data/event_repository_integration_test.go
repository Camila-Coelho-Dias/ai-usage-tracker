//go:build integration

// Testes de integração: usam o DynamoDB do LocalStack, e não um repositório falso.
// A tag "integration" deixa estes testes fora do "go test ./...", que não depende do Docker.
package data

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

// newClient sempre aponta para um endereço local com credenciais falsas,
// para que os testes nunca acessem uma conta real da AWS.
func newClient() *dynamodb.Client {
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:4566"
	}
	return dynamodb.New(dynamodb.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(endpoint),
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "test", SecretAccessKey: "test"}, nil
		}),
	})
}

// newTestRepository cria uma tabela só para o teste e a apaga no final.
// Assim, os testes não interferem uns nos outros nem nos dados do seed.
func newTestRepository(t *testing.T) *EventRepository {
	t.Helper()
	client := newClient()
	tableName := "test-" + uuid.NewString()

	// Mesmas chaves de infra/localstack/init-aws.sh.
	_, err := client.CreateTable(t.Context(), &dynamodb.CreateTableInput{
		TableName:   aws.String(tableName),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("sk"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("sk"), KeyType: types.KeyTypeRange},
		},
	})
	if err != nil {
		t.Fatalf("criar tabela (o LocalStack está no ar?): %v", err)
	}
	t.Cleanup(func() {
		// t.Context() já foi cancelado neste ponto.
		_, err := client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(tableName)})
		if err != nil {
			t.Errorf("apagar tabela: %v", err)
		}
	})

	waiter := dynamodb.NewTableExistsWaiter(client)
	if err := waiter.Wait(t.Context(), &dynamodb.DescribeTableInput{TableName: aws.String(tableName)}, 30*time.Second); err != nil {
		t.Fatalf("esperar tabela: %v", err)
	}
	return NewEventRepository(client, tableName)
}

// save grava um evento e o devolve, para comparar com o que for lido depois.
func save(t *testing.T, repository *EventRepository, developerID, timestamp string) domain.Event {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		t.Fatal(err)
	}
	event := domain.Event{
		EventID:     uuid.NewString(),
		DeveloperID: developerID,
		Tool:        domain.ToolDevin,
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   parsed,
	}
	if err := repository.Save(t.Context(), event); err != nil {
		t.Fatalf("gravar evento: %v", err)
	}
	return event
}

func TestIntegrationListRecent(t *testing.T) {
	repository := newTestRepository(t)
	// Gravados fora de ordem, para provar que a ordenação vem da tabela.
	middle := save(t, repository, "dev-1", "2026-12-10T10:00:00Z")
	newest := save(t, repository, "dev-1", "2026-12-15T10:30:00.5Z")
	oldest := save(t, repository, "dev-1", "2026-11-30T23:59:59Z")
	save(t, repository, "dev-2", "2026-12-16T10:00:00Z")

	tests := []struct {
		name        string
		developerID string
		limit       int
		want        []domain.Event
	}{
		{"do mais recente para o mais antigo", "dev-1", 20, []domain.Event{newest, middle, oldest}},
		{"respeita o limite", "dev-1", 2, []domain.Event{newest, middle}},
		{"pessoa sem eventos", "dev-3", 20, []domain.Event{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := repository.ListRecent(t.Context(), test.developerID, test.limit)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("eventos = %+v\nesperado %+v", got, test.want)
			}
		})
	}
}

func TestIntegrationListByMonth(t *testing.T) {
	repository := newTestRepository(t)
	save(t, repository, "dev-1", "2026-11-30T23:59:59.999Z")
	first := save(t, repository, "dev-1", "2026-12-01T00:00:00Z")
	last := save(t, repository, "dev-1", "2026-12-31T23:59:59.999Z")
	save(t, repository, "dev-1", "2027-01-01T00:00:00Z")
	save(t, repository, "dev-2", "2026-12-15T10:00:00Z")

	got, err := repository.ListByMonth(t.Context(), "dev-1", "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if want := []domain.Event{first, last}; !slices.Equal(got, want) {
		t.Errorf("eventos = %+v\nesperado %+v", got, want)
	}
}

func TestIntegrationListByMonthReadsAllPages(t *testing.T) {
	repository := newTestRepository(t)
	// 5 itens de cerca de 300 KB passam do limite de 1 MB por Query.
	const total = 5
	for day := 1; day <= total; day++ {
		err := repository.Save(t.Context(), domain.Event{
			EventID:     uuid.NewString(),
			DeveloperID: "dev-1",
			Tool:        strings.Repeat("x", 300*1024),
			Quantity:    1,
			Timestamp:   time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	got, err := repository.ListByMonth(t.Context(), "dev-1", "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != total {
		t.Errorf("leu %d eventos, esperado %d", len(got), total)
	}
}

func TestIntegrationPing(t *testing.T) {
	repository := newTestRepository(t)
	if err := repository.Ping(t.Context()); err != nil {
		t.Errorf("tabela existe, mas o Ping falhou: %v", err)
	}

	missing := NewEventRepository(newClient(), "tabela-que-nao-existe")
	if err := missing.Ping(t.Context()); err == nil {
		t.Error("o Ping deveria falhar quando a tabela não existe")
	}
}
