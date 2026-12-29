package domain

import (
	"errors"
	"strings"
)

// ErrDeveloperNotFound indica que a pessoa não tem nenhum evento gravado.
var ErrDeveloperNotFound = errors.New("nenhum evento encontrado para este developer_id")

// FieldError descreve um problema em um campo da requisição.
type FieldError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// ValidationError reúne todos os problemas encontrados, não só o primeiro.
type ValidationError struct {
	Errors []FieldError
}

// Error faz ValidationError satisfazer a interface error do Go.
func (e *ValidationError) Error() string {
	return "campos inválidos: " + strings.Join(e.Fields(), ", ")
}

// Fields devolve só os nomes dos campos, para registrar no log.
func (e *ValidationError) Fields() []string {
	fields := make([]string, 0, len(e.Errors))
	for _, fieldError := range e.Errors {
		fields = append(fields, fieldError.Field)
	}
	return fields
}

// NewValidationError cria um ValidationError com um único problema.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Errors: []FieldError{{Field: field, Message: message}}}
}
