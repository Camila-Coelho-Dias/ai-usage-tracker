package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"ai-usage-tracker/api/internal/domain"
)

type errorResponse struct {
	Errors []domain.FieldError `json:"errors"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// O status já foi enviado; se a conexão cair aqui, não há o que responder.
	_ = json.NewEncoder(w).Encode(body)
}

// writeError é o único lugar que transforma erro em status HTTP.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	// errors.AsType procura, na cadeia de erros, um do tipo ValidationError.
	if validationError, ok := errors.AsType[*domain.ValidationError](err); ok {
		h.logger.Warn("requisição inválida", "request_id", requestID(r), "invalid_fields", validationError.Fields())
		writeJSON(w, http.StatusBadRequest, errorResponse{Errors: validationError.Errors})
		return
	}

	if errors.Is(err, domain.ErrDeveloperNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Errors: []domain.FieldError{{Field: "developer_id", Message: err.Error()}},
		})
		return
	}

	// Falha inesperada: o detalhe vai para o log e o cliente recebe uma mensagem genérica.
	h.logger.Error("erro inesperado", "request_id", requestID(r), "error", err)
	writeInternalError(w)
}

func writeInternalError(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, errorResponse{
		Errors: []domain.FieldError{{Message: "erro interno, tente novamente mais tarde"}},
	})
}

// jsonError traduz falhas de leitura do JSON para o mesmo formato da validação.
func jsonError(err error) error {
	if typeError, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && typeError.Field != "" {
		return domain.NewValidationError(typeError.Field, "tem um tipo de dado inválido")
	}
	return domain.NewValidationError("body", "deve ser um objeto JSON válido")
}
