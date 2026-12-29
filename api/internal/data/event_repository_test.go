package data

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

func TestToItemBuildsKeys(t *testing.T) {
	item := toItem(domain.Event{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Timestamp:   time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC),
	})

	if item.PK != "DEV#dev-123" {
		t.Errorf("pk = %q", item.PK)
	}
	if item.SK != "2026-12-15T10:30:00.000Z#8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c" {
		t.Errorf("sk = %q", item.SK)
	}
}

func TestSortKeyFollowsTimeOrder(t *testing.T) {
	// Sem as 3 casas fixas, "10:30:00Z" ficaria depois de "10:30:00.500Z" como texto.
	earlier := toItem(domain.Event{EventID: "b", Timestamp: time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)})
	later := toItem(domain.Event{EventID: "a", Timestamp: time.Date(2026, 12, 15, 10, 30, 0, 500_000_000, time.UTC)})

	if earlier.SK >= later.SK {
		t.Errorf("ordem errada: %q deveria vir antes de %q", earlier.SK, later.SK)
	}
}
