package service

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

func event(tool string, quantity, cost float64, day int) domain.Event {
	return domain.Event{
		Tool:      tool,
		Quantity:  quantity,
		CostUSD:   cost,
		Timestamp: time.Date(2026, 12, day, 10, 0, 0, 0, time.UTC),
	}
}

func TestCalculateSummary(t *testing.T) {
	summary := calculateSummary("dev-123", "2026-12", []domain.Event{
		event(domain.ToolDevin, 2, 4.50, 1),
		event(domain.ToolCopilot, 15, 0.60, 20), // a mais recente, fora de ordem de propósito
		event(domain.ToolDevin, 1.5, 3.375, 10),
	})

	if summary.TotalEvents != 3 {
		t.Errorf("total_events = %d, esperado 3", summary.TotalEvents)
	}
	if summary.TotalCostUSD != 8.48 { // 8.475 arredondado
		t.Errorf("total_cost_usd = %v, esperado 8.48", summary.TotalCostUSD)
	}

	wantByTool := map[string]domain.ToolSummary{
		domain.ToolDevin:   {Quantity: 3.5, CostUSD: 7.88, Events: 2},
		domain.ToolCopilot: {Quantity: 15, CostUSD: 0.60, Events: 1},
		domain.ToolBedrock: {},
	}
	for tool, want := range wantByTool {
		if got := summary.ByTool[tool]; got != want {
			t.Errorf("by_tool[%s] = %+v, esperado %+v", tool, got, want)
		}
	}

	wantLast := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	if summary.LastActivity == nil || !summary.LastActivity.Equal(wantLast) {
		t.Errorf("last_activity = %v, esperado %v", summary.LastActivity, wantLast)
	}
}

func TestCalculateSummaryRoundsOnlyAtTheEnd(t *testing.T) {
	// 3 x 0.004 = 0.012, que vira 0.01. Arredondando cada evento, daria 0.
	summary := calculateSummary("dev-123", "2026-12", []domain.Event{
		event(domain.ToolBedrock, 10, 0.004, 1),
		event(domain.ToolBedrock, 10, 0.004, 2),
		event(domain.ToolBedrock, 10, 0.004, 3),
	})

	if summary.TotalCostUSD != 0.01 {
		t.Errorf("total_cost_usd = %v, esperado 0.01", summary.TotalCostUSD)
	}
}

func TestCalculateSummaryEmptyMonth(t *testing.T) {
	summary := calculateSummary("dev-123", "2026-12", nil)

	if summary.TotalEvents != 0 || summary.TotalCostUSD != 0 {
		t.Errorf("esperava totais zerados, veio %+v", summary)
	}
	if summary.LastActivity != nil {
		t.Errorf("last_activity = %v, esperado nil", summary.LastActivity)
	}
	if len(summary.ByTool) != 3 {
		t.Errorf("by_tool tem %d ferramentas, esperado 3", len(summary.ByTool))
	}
}
