package handler

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
)

// contextKey é um tipo próprio para a chave não colidir com a de outros pacotes.
type contextKey string

const requestIDKey contextKey = "request_id"

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey).(string)
	return id
}

// statusRecorder guarda o status enviado, porque o ResponseWriter não permite lê-lo depois.
type statusRecorder struct {
	http.ResponseWriter // embutido: herda os métodos Header e Write
	status              int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// logRequests gera o request_id, captura panics e registra uma linha por requisição.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := uuid.NewString()
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey, id))
		w.Header().Set("X-Request-ID", id)

		// O Go responde 200 quando o handler não chama WriteHeader.
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		// defer roda quando a função termina, mesmo se o handler entrar em panic.
		defer func() {
			if cause := recover(); cause != nil {
				logger.Error("panic", "request_id", id, "error", cause, "stack", string(debug.Stack()))
				writeInternalError(recorder)
			}
			logger.Log(r.Context(), logLevel(r.URL.Path, recorder.status), "requisição",
				"request_id", id,
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()

		next.ServeHTTP(recorder, r)
	})
}

func logLevel(path string, status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	case path == "/health":
		return slog.LevelDebug // chamado o tempo todo; em INFO poluiria o log
	default:
		return slog.LevelInfo
	}
}
