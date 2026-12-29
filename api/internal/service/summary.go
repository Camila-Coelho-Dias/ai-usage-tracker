package service

import (
	"math"

	"ai-usage-tracker/api/internal/domain"
)

// calculateSummary soma os eventos de um mês, no total e por ferramenta.
func calculateSummary(developerID, month string, events []domain.Event) domain.Summary {
	summary := domain.Summary{
		DeveloperID: developerID,
		Month:       month,
		TotalEvents: len(events),
		ByTool:      make(map[string]domain.ToolSummary),
	}

	// Começa com as 3 ferramentas zeradas, para que todas apareçam na resposta.
	for _, tool := range domain.Tools {
		summary.ByTool[tool] = domain.ToolSummary{}
	}

	for _, event := range events {
		summary.TotalCostUSD += event.CostUSD

		toolSummary := summary.ByTool[event.Tool]
		toolSummary.Quantity += event.Quantity
		toolSummary.CostUSD += event.CostUSD
		toolSummary.Events++
		summary.ByTool[event.Tool] = toolSummary

		if summary.LastActivity == nil || event.Timestamp.After(*summary.LastActivity) {
			summary.LastActivity = &event.Timestamp
		}
	}

	// Arredonda só no fim: arredondar cada evento acumularia diferença.
	summary.TotalCostUSD = roundToCents(summary.TotalCostUSD)
	for tool, toolSummary := range summary.ByTool {
		toolSummary.CostUSD = roundToCents(toolSummary.CostUSD)
		summary.ByTool[tool] = toolSummary
	}

	return summary
}

func roundToCents(value float64) float64 {
	return math.Round(value*100) / 100
}
