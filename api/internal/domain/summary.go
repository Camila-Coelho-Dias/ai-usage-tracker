package domain

import "time"

// Summary é o resumo do consumo de uma pessoa em um mês.
type Summary struct {
	DeveloperID  string                 `json:"developer_id"`
	Month        string                 `json:"month"`
	TotalCostUSD float64                `json:"total_cost_usd"`
	TotalEvents  int                    `json:"total_events"`
	ByTool       map[string]ToolSummary `json:"by_tool"`
	LastActivity *time.Time             `json:"last_activity"` // ponteiro: vira null quando não há evento no mês
}

type ToolSummary struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}
