// Package domain contém os conceitos do negócio. Não importa nenhuma outra camada.
package domain

import "time"

const (
	ToolDevin   = "devin"
	ToolCopilot = "copilot"
	ToolBedrock = "bedrock"
)

// Tools lista as ferramentas aceitas.
var Tools = []string{ToolDevin, ToolCopilot, ToolBedrock}

// Event é um evento de consumo já validado.
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}
