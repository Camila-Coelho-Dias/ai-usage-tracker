package service

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/google/uuid"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	monthLayout  = "2006-01" // em Go, o formato de data é escrito com a data de referência 2006-01-02 15:04:05
)

// EventInput é o corpo do POST /events, ainda sem validação.
// Quantity e CostUSD são ponteiros para diferenciar campo ausente (nil) de zero.
type EventInput struct {
	EventID     string   `json:"event_id"`
	DeveloperID string   `json:"developer_id"`
	Tool        string   `json:"tool"`
	Quantity    *float64 `json:"quantity"`
	CostUSD     *float64 `json:"cost_usd"`
	Timestamp   string   `json:"timestamp"`
}

// validateEvent confere todos os campos e acumula os erros.
// Se não houver nenhum, devolve o evento pronto para gravar.
func validateEvent(input EventInput, now time.Time) (domain.Event, error) {
	var fieldErrors []domain.FieldError
	addError := func(field, message string) {
		fieldErrors = append(fieldErrors, domain.FieldError{Field: field, Message: message})
	}

	eventID, err := uuid.Parse(input.EventID)
	if input.EventID == "" {
		addError("event_id", "é obrigatório")
	} else if err != nil || len(input.EventID) != 36 {
		// uuid.Parse também aceita formatos como "{...}" e "urn:uuid:..."; o tamanho garante o padrão com hifens.
		addError("event_id", "deve ser um UUID válido")
	}

	developerID := strings.TrimSpace(input.DeveloperID)
	if developerID == "" {
		addError("developer_id", "é obrigatório")
	}

	if !slices.Contains(domain.Tools, input.Tool) {
		addError("tool", "deve ser um de: "+strings.Join(domain.Tools, ", "))
	}

	if input.Quantity == nil {
		addError("quantity", "é obrigatório")
	} else if *input.Quantity <= 0 {
		addError("quantity", "deve ser maior que 0")
	}

	if input.CostUSD == nil {
		addError("cost_usd", "é obrigatório")
	} else if *input.CostUSD < 0 {
		addError("cost_usd", "deve ser maior ou igual a 0")
	}

	timestamp, err := time.Parse(time.RFC3339, input.Timestamp)
	if input.Timestamp == "" {
		addError("timestamp", "é obrigatório")
	} else if err != nil {
		addError("timestamp", "deve estar no formato ISO-8601, ex.: 2026-12-15T10:30:00Z")
	} else if timestamp.After(now) {
		addError("timestamp", "não pode estar no futuro")
	}

	if len(fieldErrors) > 0 {
		return domain.Event{}, &domain.ValidationError{Errors: fieldErrors}
	}

	return domain.Event{
		EventID:     eventID.String(),
		DeveloperID: developerID,
		Tool:        input.Tool,
		Quantity:    *input.Quantity,
		CostUSD:     *input.CostUSD,
		Timestamp:   timestamp.UTC().Truncate(time.Millisecond),
	}, nil
}

// parseLimit converte o parâmetro limit. Vazio significa o valor padrão.
func parseLimit(value string) (int, error) {
	if value == "" {
		return defaultLimit, nil
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > maxLimit {
		return 0, domain.NewValidationError("limit", "deve ser um número inteiro de 1 a 100")
	}
	return limit, nil
}

// parseMonth valida o parâmetro month. Vazio significa o mês corrente em UTC.
func parseMonth(value string, now time.Time) (string, error) {
	if value == "" {
		return now.UTC().Format(monthLayout), nil
	}
	if _, err := time.Parse(monthLayout, value); err != nil {
		return "", domain.NewValidationError("month", "deve estar no formato AAAA-MM, ex.: 2026-12")
	}
	return value, nil
}
