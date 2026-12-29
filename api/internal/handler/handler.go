// Package handler cuida do HTTP: rotas, leitura do JSON e status das respostas.
package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"ai-usage-tracker/api/internal/domain"
	"ai-usage-tracker/api/internal/service"
)

const (
	maxBodyBytes  = 1 << 20 // 1 MB
	healthTimeout = 3 * time.Second
)

type Handler struct {
	service *service.EventService
	logger  *slog.Logger
}

// New monta as rotas e envolve todas elas com o middleware de log.
func New(eventService *service.EventService, logger *slog.Logger) http.Handler {
	h := &Handler{service: eventService, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", h.createEvent)
	mux.HandleFunc("GET /developers/{developer_id}/events", h.listEvents)
	mux.HandleFunc("GET /developers/{developer_id}/summary", h.getSummary)
	mux.HandleFunc("GET /health", h.health)

	return logRequests(logger, mux)
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		h.writeError(w, r, domain.NewValidationError("body", "não foi possível ler o corpo (máximo de 1 MB)"))
		return
	}

	var input service.EventInput
	if err := json.Unmarshal(body, &input); err != nil {
		h.writeError(w, r, jsonError(err))
		return
	}

	event, err := h.service.CreateEvent(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

// eventListItem não repete o developer_id, que já está na URL.
type eventListItem struct {
	EventID   string    `json:"event_id"`
	Tool      string    `json:"tool"`
	Quantity  float64   `json:"quantity"`
	CostUSD   float64   `json:"cost_usd"`
	Timestamp time.Time `json:"timestamp"`
}

type eventListResponse struct {
	Items []eventListItem `json:"items"`
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.service.ListEvents(r.Context(), r.PathValue("developer_id"), r.URL.Query().Get("limit"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	response := eventListResponse{Items: make([]eventListItem, 0, len(events))}
	for _, event := range events {
		response.Items = append(response.Items, eventListItem{
			EventID:   event.EventID,
			Tool:      event.Tool,
			Quantity:  event.Quantity,
			CostUSD:   event.CostUSD,
			Timestamp: event.Timestamp,
		})
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetSummary(r.Context(), r.PathValue("developer_id"), r.URL.Query().Get("month"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()

	if err := h.service.CheckHealth(ctx); err != nil {
		h.logger.Error("health check falhou", "request_id", requestID(r), "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
