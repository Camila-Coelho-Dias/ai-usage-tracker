// Package service contém as regras de negócio: validação, listagem e resumo.
package service

import (
	"context"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

// EventRepository é o que o service precisa do banco de dados.
// A interface fica aqui, do lado de quem usa: assim o service não conhece o
// DynamoDB e os testes podem usar um repositório falso.
type EventRepository interface {
	Save(ctx context.Context, event domain.Event) error
	ListRecent(ctx context.Context, developerID string, limit int) ([]domain.Event, error)
	ListByMonth(ctx context.Context, developerID, month string) ([]domain.Event, error)
	Ping(ctx context.Context) error
}

type EventService struct {
	repository EventRepository
	now        func() time.Time
}

// New recebe a função de relógio para que os testes possam fixar o "agora".
func New(repository EventRepository, now func() time.Time) *EventService {
	return &EventService{repository: repository, now: now}
}

func (s *EventService) CreateEvent(ctx context.Context, input EventInput) (domain.Event, error) {
	event, err := validateEvent(input, s.now())
	if err != nil {
		return domain.Event{}, err
	}
	if err := s.repository.Save(ctx, event); err != nil {
		return domain.Event{}, err
	}
	return event, nil
}

// ListEvents devolve os eventos do mais recente para o mais antigo.
func (s *EventService) ListEvents(ctx context.Context, developerID, limitParam string) ([]domain.Event, error) {
	limit, err := parseLimit(limitParam)
	if err != nil {
		return nil, err
	}
	events, err := s.repository.ListRecent(ctx, developerID, limit)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, domain.ErrDeveloperNotFound
	}
	return events, nil
}

// GetSummary calcula o resumo de um mês.
func (s *EventService) GetSummary(ctx context.Context, developerID, monthParam string) (domain.Summary, error) {
	month, err := parseMonth(monthParam, s.now())
	if err != nil {
		return domain.Summary{}, err
	}
	events, err := s.repository.ListByMonth(ctx, developerID, month)
	if err != nil {
		return domain.Summary{}, err
	}

	// Mês vazio: um evento em qualquer outro mês basta para saber que a pessoa
	// existe. Se existir, o resumo sai zerado; se não, é 404.
	if len(events) == 0 {
		anyEvent, err := s.repository.ListRecent(ctx, developerID, 1)
		if err != nil {
			return domain.Summary{}, err
		}
		if len(anyEvent) == 0 {
			return domain.Summary{}, domain.ErrDeveloperNotFound
		}
	}

	return calculateSummary(developerID, month, events), nil
}

// CheckHealth confirma que o banco está acessível.
func (s *EventService) CheckHealth(ctx context.Context) error {
	return s.repository.Ping(ctx)
}
