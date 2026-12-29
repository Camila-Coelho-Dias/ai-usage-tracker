package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

const validBody = `{
	"event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
	"developer_id": "dev-123",
	"tool": "devin",
	"quantity": 2,
	"cost_usd": 4.5,
	"timestamp": "2026-12-15T10:30:00Z"
}`

// fakeRepository substitui o DynamoDB: guarda os eventos em memória.
type fakeRepository struct {
	events     []domain.Event
	err        error // se preenchido, toda operação falha com ele
	panicOnGet bool
}

func (f *fakeRepository) Save(_ context.Context, event domain.Event) error {
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, event)
	return nil
}

func (f *fakeRepository) ListRecent(_ context.Context, _ string, _ int) ([]domain.Event, error) {
	if f.panicOnGet {
		panic("falha simulada")
	}
	return f.events, f.err
}

func (f *fakeRepository) ListByMonth(_ context.Context, _, month string) ([]domain.Event, error) {
	var events []domain.Event
	for _, event := range f.events {
		if event.Timestamp.Format("2006-01") == month {
			events = append(events, event)
		}
	}
	return events, f.err
}

func (f *fakeRepository) Ping(_ context.Context) error { return f.err }

// send faz uma requisição na API completa (rotas + middleware) e devolve a resposta e os logs.
func send(repository *fakeRepository, method, path, body string) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	now := func() time.Time { return time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC) }
	api := New(service.New(repository, now), logger)

	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	return response, logs.String()
}

func savedEvent() domain.Event {
	return domain.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    2,
		CostUSD:     4.5,
		Timestamp:   time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC),
	}
}

func TestStatusCodes(t *testing.T) {
	withEvent := []domain.Event{savedEvent()}
	databaseDown := errors.New("conexão recusada")

	tests := []struct {
		name       string
		repository *fakeRepository
		method     string
		path       string
		body       string
		want       int
	}{
		{"cria evento", &fakeRepository{}, "POST", "/events", validBody, 201},
		{"evento inválido", &fakeRepository{}, "POST", "/events", `{}`, 400},
		{"JSON malformado", &fakeRepository{}, "POST", "/events", `{"tool":`, 400},
		{"corpo vazio", &fakeRepository{}, "POST", "/events", ``, 400},
		{"banco fora ao criar", &fakeRepository{err: databaseDown}, "POST", "/events", validBody, 500},
		{"lista eventos", &fakeRepository{events: withEvent}, "GET", "/developers/dev-123/events", "", 200},
		{"limit inválido", &fakeRepository{events: withEvent}, "GET", "/developers/dev-123/events?limit=101", "", 400},
		{"lista de pessoa sem eventos", &fakeRepository{}, "GET", "/developers/x/events", "", 404},
		{"banco fora ao listar", &fakeRepository{err: databaseDown}, "GET", "/developers/x/events", "", 500},
		{"resumo do mês", &fakeRepository{events: withEvent}, "GET", "/developers/dev-123/summary?month=2026-12", "", 200},
		{"month inválido", &fakeRepository{events: withEvent}, "GET", "/developers/dev-123/summary?month=abc", "", 400},
		{"resumo de pessoa sem eventos", &fakeRepository{}, "GET", "/developers/x/summary", "", 404},
		{"banco fora ao resumir", &fakeRepository{err: databaseDown}, "GET", "/developers/x/summary", "", 500},
		{"health com banco no ar", &fakeRepository{}, "GET", "/health", "", 200},
		{"health com banco fora", &fakeRepository{err: databaseDown}, "GET", "/health", "", 503},
		{"rota inexistente", &fakeRepository{}, "GET", "/nada", "", 404},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, _ := send(test.repository, test.method, test.path, test.body)
			if response.Code != test.want {
				t.Errorf("status = %d, esperado %d; corpo: %s", response.Code, test.want, response.Body)
			}
		})
	}
}

func TestInvalidEventReturnsAllErrors(t *testing.T) {
	body := strings.Replace(validBody, `"devin"`, `"chatgpt"`, 1)
	body = strings.Replace(body, `"quantity": 2`, `"quantity": 0`, 1)

	repository := &fakeRepository{}
	response, _ := send(repository, "POST", "/events", body)

	want := `{"errors":[` +
		`{"field":"tool","message":"deve ser um de: devin, copilot, bedrock"},` +
		`{"field":"quantity","message":"deve ser maior que 0"}]}`
	if got := strings.TrimSpace(response.Body.String()); got != want {
		t.Errorf("corpo = %s\nesperado %s", got, want)
	}
	if len(repository.events) != 0 {
		t.Error("evento inválido não deveria ser gravado")
	}
}

func TestWrongJSONTypeNamesTheField(t *testing.T) {
	body := strings.Replace(validBody, `"quantity": 2`, `"quantity": "dois"`, 1)

	response, _ := send(&fakeRepository{}, "POST", "/events", body)

	want := `{"errors":[{"field":"quantity","message":"tem um tipo de dado inválido"}]}`
	if got := strings.TrimSpace(response.Body.String()); response.Code != 400 || got != want {
		t.Errorf("status %d, corpo = %s\nesperado %s", response.Code, got, want)
	}
}

func TestSummaryOfMonthWithoutEventsIsZeroed(t *testing.T) {
	repository := &fakeRepository{events: []domain.Event{savedEvent()}}

	response, _ := send(repository, "GET", "/developers/dev-123/summary?month=2026-11", "")

	want := `{"developer_id":"dev-123","month":"2026-11","total_cost_usd":0,"total_events":0,"by_tool":{` +
		`"bedrock":{"quantity":0,"cost_usd":0,"events":0},` +
		`"copilot":{"quantity":0,"cost_usd":0,"events":0},` +
		`"devin":{"quantity":0,"cost_usd":0,"events":0}},"last_activity":null}`
	if got := strings.TrimSpace(response.Body.String()); response.Code != 200 || got != want {
		t.Errorf("status %d, corpo = %s\nesperado %s", response.Code, got, want)
	}
}

func TestInternalErrorIsLoggedButNotExposed(t *testing.T) {
	response, logs := send(&fakeRepository{err: errors.New("senha secreta")}, "POST", "/events", validBody)

	if strings.Contains(response.Body.String(), "senha secreta") {
		t.Error("o erro original vazou na resposta")
	}
	if !strings.Contains(logs, "senha secreta") {
		t.Error("o erro original deveria estar no log")
	}
}

func TestMiddlewareLogsRequest(t *testing.T) {
	tests := []struct {
		name       string
		repository *fakeRepository
		path       string
		wantStatus int
		wantLevel  string
	}{
		{"sucesso", &fakeRepository{events: []domain.Event{savedEvent()}}, "/developers/dev-123/events", 200, "INFO"},
		{"health com sucesso", &fakeRepository{}, "/health", 200, "DEBUG"},
		{"rota inexistente", &fakeRepository{}, "/nada", 404, "WARN"},
		{"erro interno", &fakeRepository{err: errors.New("falha")}, "/developers/x/events", 500, "ERROR"},
		{"panic", &fakeRepository{panicOnGet: true}, "/developers/x/events", 500, "ERROR"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, logs := send(test.repository, "GET", test.path, "")

			// A linha da requisição é sempre a última registrada.
			lines := strings.Split(strings.TrimSpace(logs), "\n")
			var entry struct {
				Level     string `json:"level"`
				RequestID string `json:"request_id"`
				Method    string `json:"method"`
				Path      string `json:"path"`
				Status    int    `json:"status"`
			}
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &entry); err != nil {
				t.Fatalf("log não é JSON: %v", err)
			}

			if response.Code != test.wantStatus || entry.Status != test.wantStatus {
				t.Errorf("status respondido %d, registrado %d, esperado %d", response.Code, entry.Status, test.wantStatus)
			}
			if entry.Level != test.wantLevel {
				t.Errorf("nível = %s, esperado %s", entry.Level, test.wantLevel)
			}
			if entry.Method != http.MethodGet || entry.Path != test.path {
				t.Errorf("registrou %s %s", entry.Method, entry.Path)
			}
			if entry.RequestID == "" || entry.RequestID != response.Header().Get("X-Request-ID") {
				t.Errorf("request_id do log (%q) difere do header (%q)", entry.RequestID, response.Header().Get("X-Request-ID"))
			}
		})
	}
}
