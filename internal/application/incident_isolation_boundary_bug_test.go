package application

import (
	"context"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

type isolationBoundaryClock struct {
	now time.Time
}

func (c isolationBoundaryClock) Now() time.Time {
	return c.now
}

func TestIncidentCreateKeepsAutomaticIsolationOnReportBoundary(t *testing.T) {
	deps := newTestDeps(t)
	deferredApplicationClock := time.Date(2042, time.March, 14, 9, 26, 53, 0, time.UTC)
	deps.Clock = isolationBoundaryClock{now: deferredApplicationClock}
	services := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin-boundary", Name: "Boundary Admin", Role: "admin"}

	kitchen, err := services.Kitchen.Create(ctx, CreateKitchenInput{Name: "boundary-kitchen"}, admin)
	if err != nil {
		t.Fatalf("create kitchen: %v", err)
	}
	equipment, err := services.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: kitchen.ID,
		Name:      "high-risk-range",
		Type:      domain.EquipmentOven,
		RiskLevel: domain.RiskLevelHigh,
	}, admin)
	if err != nil {
		t.Fatalf("create equipment: %v", err)
	}

	incident, err := services.Incident.Create(ctx, CreateIncidentInput{
		EquipmentID:    equipment.ID,
		Category:       domain.CategoryGas,
		RiskLevel:      domain.RiskLevelHigh,
		Title:          "automatic isolation boundary",
		OccurredAt:     time.Now().UTC(),
		IdempotencyKey: "isolation-boundary",
	}, domain.Actor{ID: "volunteer-boundary", Name: "Boundary Volunteer", Role: "volunteer"})
	if err != nil {
		t.Fatalf("create high-risk incident: %v", err)
	}
	if incident.Status != domain.IncidentStatusIsolated {
		t.Fatalf("status=%s, want isolated", incident.Status)
	}
	if incident.IsolatedAt.IsZero() {
		t.Fatal("automatic isolation has no audit boundary")
	}
	if !incident.IsolatedAt.Equal(incident.ReportedAt) {
		t.Fatalf("automatic isolation %v drifted from report boundary %v", incident.IsolatedAt, incident.ReportedAt)
	}
	if incident.IsolatedAt.Equal(deferredApplicationClock) {
		t.Fatal("application follow-up clock overwrote the incident's initial isolation boundary")
	}
}
