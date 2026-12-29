package service

import (
	"errors"
	"slices"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

var testNow = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

// number devolve um ponteiro, porque Quantity e CostUSD são *float64.
func number(value float64) *float64 { return &value }

func validInput() EventInput {
	return EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    number(12.5),
		CostUSD:     number(28.13),
		Timestamp:   "2026-12-15T10:30:00Z",
	}
}

func TestValidateEvent(t *testing.T) {
	tests := []struct {
		name       string
		change     func(input *EventInput) // altera um evento válido
		wantFields []string                // campos que devem ter erro; vazio = válido
	}{
		{"evento válido", func(i *EventInput) {}, nil},
		{"custo zero é permitido", func(i *EventInput) { i.CostUSD = number(0) }, nil},
		{"timestamp igual a agora é permitido", func(i *EventInput) { i.Timestamp = "2026-12-15T12:00:00Z" }, nil},
		{"event_id ausente", func(i *EventInput) { i.EventID = "" }, []string{"event_id"}},
		{"event_id não é UUID", func(i *EventInput) { i.EventID = "abc" }, []string{"event_id"}},
		{"event_id sem hifens", func(i *EventInput) { i.EventID = "8f14e45fceea4c6aa1b23d4e5f6a7b8c" }, []string{"event_id"}},
		{"developer_id ausente", func(i *EventInput) { i.DeveloperID = "" }, []string{"developer_id"}},
		{"developer_id só com espaços", func(i *EventInput) { i.DeveloperID = "   " }, []string{"developer_id"}},
		{"ferramenta desconhecida", func(i *EventInput) { i.Tool = "chatgpt" }, []string{"tool"}},
		{"quantity ausente", func(i *EventInput) { i.Quantity = nil }, []string{"quantity"}},
		{"quantity zero", func(i *EventInput) { i.Quantity = number(0) }, []string{"quantity"}},
		{"cost_usd ausente", func(i *EventInput) { i.CostUSD = nil }, []string{"cost_usd"}},
		{"cost_usd negativo", func(i *EventInput) { i.CostUSD = number(-0.01) }, []string{"cost_usd"}},
		{"timestamp ausente", func(i *EventInput) { i.Timestamp = "" }, []string{"timestamp"}},
		{"timestamp em outro formato", func(i *EventInput) { i.Timestamp = "15/12/2026 10:30" }, []string{"timestamp"}},
		{"timestamp no futuro", func(i *EventInput) { i.Timestamp = "2026-12-15T12:00:01Z" }, []string{"timestamp"}},
		{"timestamp no futuro em outro fuso", func(i *EventInput) { i.Timestamp = "2026-12-15T10:30:00-03:00" }, []string{"timestamp"}},
		{
			"vários erros juntos",
			func(i *EventInput) { i.Tool = "chatgpt"; i.Quantity = number(-1); i.CostUSD = nil },
			[]string{"tool", "quantity", "cost_usd"},
		},
		{
			"corpo vazio aponta todos os campos",
			func(i *EventInput) { *i = EventInput{} },
			[]string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validInput()
			test.change(&input)

			_, err := validateEvent(input, testNow)

			var gotFields []string
			if validationError, ok := errors.AsType[*domain.ValidationError](err); ok {
				gotFields = validationError.Fields()
			} else if err != nil {
				t.Fatalf("tipo de erro inesperado: %v", err)
			}
			if !slices.Equal(gotFields, test.wantFields) {
				t.Errorf("campos com erro = %v, esperado %v", gotFields, test.wantFields)
			}
		})
	}
}

func TestValidateEventNormalizesTimestampToUTC(t *testing.T) {
	input := validInput()
	input.Timestamp = "2026-12-15T07:30:00.123456-03:00"

	event, err := validateEvent(input, testNow)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	want := time.Date(2026, 12, 15, 10, 30, 0, 123_000_000, time.UTC)
	if event.Timestamp != want {
		t.Errorf("timestamp = %v, esperado %v", event.Timestamp, want)
	}
}

func TestParseLimit(t *testing.T) {
	tests := []struct {
		value   string
		want    int
		wantErr bool
	}{
		{"", 20, false},
		{"1", 1, false},
		{"100", 100, false},
		{"0", 0, true},
		{"101", 0, true},
		{"-5", 0, true},
		{"abc", 0, true},
	}
	for _, test := range tests {
		got, err := parseLimit(test.value)
		if got != test.want || (err != nil) != test.wantErr {
			t.Errorf("parseLimit(%q) = %d, %v", test.value, got, err)
		}
	}
}

func TestParseMonth(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantErr bool
	}{
		{"", "2026-12", false},
		{"2026-01", "2026-01", false},
		{"abc", "", true},
		{"2026-13", "", true},
		{"2026-1", "", true},
		{"2026-12-15", "", true},
	}
	for _, test := range tests {
		got, err := parseMonth(test.value, testNow)
		if got != test.want || (err != nil) != test.wantErr {
			t.Errorf("parseMonth(%q) = %q, %v", test.value, got, err)
		}
	}
}

func TestParseMonthUsesUTC(t *testing.T) {
	// 31/12 às 22h em UTC-3 já é 1º de janeiro em UTC.
	brasilia := time.FixedZone("UTC-3", -3*60*60)
	now := time.Date(2026, 12, 31, 22, 0, 0, 0, brasilia)

	got, _ := parseMonth("", now)
	if got != "2027-01" {
		t.Errorf("mês = %q, esperado 2027-01", got)
	}
}
