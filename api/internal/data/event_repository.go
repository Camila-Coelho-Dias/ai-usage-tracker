// Package data implementa o acesso ao DynamoDB.
package data

import (
	"context"
	"fmt"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const timestampLayout = "2006-01-02T15:04:05.000Z"

// EventRepository implementa a interface service.EventRepository.
type EventRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewEventRepository(client *dynamodb.Client, tableName string) *EventRepository {
	return &EventRepository{client: client, tableName: tableName}
}

// eventItem é o formato do evento dentro da tabela.
type eventItem struct {
	PK          string  `dynamodbav:"pk"`
	SK          string  `dynamodbav:"sk"`
	EventID     string  `dynamodbav:"event_id"`
	DeveloperID string  `dynamodbav:"developer_id"`
	Tool        string  `dynamodbav:"tool"`
	Quantity    float64 `dynamodbav:"quantity"`
	CostUSD     float64 `dynamodbav:"cost_usd"`
	Timestamp   string  `dynamodbav:"timestamp"`
}

func partitionKey(developerID string) string {
	return "DEV#" + developerID
}

func toItem(event domain.Event) eventItem {
	timestamp := event.Timestamp.UTC().Format(timestampLayout)
	return eventItem{
		PK:          partitionKey(event.DeveloperID),
		SK:          timestamp + "#" + event.EventID,
		EventID:     event.EventID,
		DeveloperID: event.DeveloperID,
		Tool:        event.Tool,
		Quantity:    event.Quantity,
		CostUSD:     event.CostUSD,
		Timestamp:   timestamp,
	}
}

func (i eventItem) toEvent() (domain.Event, error) {
	timestamp, err := time.Parse(timestampLayout, i.Timestamp)
	if err != nil {
		return domain.Event{}, fmt.Errorf("ler timestamp do evento %s: %w", i.EventID, err)
	}
	return domain.Event{
		EventID:     i.EventID,
		DeveloperID: i.DeveloperID,
		Tool:        i.Tool,
		Quantity:    i.Quantity,
		CostUSD:     i.CostUSD,
		Timestamp:   timestamp,
	}, nil
}

func (r *EventRepository) Save(ctx context.Context, event domain.Event) error {
	item, err := attributevalue.MarshalMap(toItem(event))
	if err != nil {
		return fmt.Errorf("converter evento para o DynamoDB: %w", err)
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("gravar evento no DynamoDB: %w", err)
	}
	return nil
}

// ListRecent busca os últimos eventos da pessoa, do mais recente para o mais antigo.
func (r *EventRepository) ListRecent(ctx context.Context, developerID string, limit int) ([]domain.Event, error) {
	output, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: partitionKey(developerID)},
		},
		ScanIndexForward: aws.Bool(false), // ordem decrescente da sort key
		Limit:            aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, fmt.Errorf("listar eventos no DynamoDB: %w", err)
	}
	return toEvents(output.Items)
}

// ListByMonth busca todos os eventos da pessoa em um mês
func (r *EventRepository) ListByMonth(ctx context.Context, developerID, month string) ([]domain.Event, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :month)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":    &types.AttributeValueMemberS{Value: partitionKey(developerID)},
			":month": &types.AttributeValueMemberS{Value: month},
		},
	}

	// Cada Query devolve no máximo 1 MB. LastEvaluatedKey diz onde a página
	// parou; quando vem vazio, não há mais nada para ler.
	var items []map[string]types.AttributeValue
	for {
		output, err := r.client.Query(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("buscar eventos do mês no DynamoDB: %w", err)
		}
		items = append(items, output.Items...)

		if len(output.LastEvaluatedKey) == 0 {
			break
		}
		input.ExclusiveStartKey = output.LastEvaluatedKey
	}
	return toEvents(items)
}

// Ping confirma que a tabela existe e está acessível.
func (r *EventRepository) Ping(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.tableName),
	})
	if err != nil {
		return fmt.Errorf("acessar tabela %s: %w", r.tableName, err)
	}
	return nil
}

func toEvents(rawItems []map[string]types.AttributeValue) ([]domain.Event, error) {
	var items []eventItem
	if err := attributevalue.UnmarshalListOfMaps(rawItems, &items); err != nil {
		return nil, fmt.Errorf("converter itens do DynamoDB: %w", err)
	}

	events := make([]domain.Event, 0, len(items))
	for _, item := range items {
		event, err := item.toEvent()
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}
