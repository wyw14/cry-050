package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCompletedRepairPublishesDowntimeImpactSnapshot(t *testing.T) {
	repair, err := NewRepair(ID("incident-downtime"), ID("equipment-primary"))
	if err != nil {
		t.Fatalf("NewRepair: %v", err)
	}
	if err := repair.Complete(Actor{ID: "volunteer-1", Name: "Volunteer"}); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	payload, err := json.Marshal(repair)
	if err != nil {
		t.Fatalf("marshal repair: %v", err)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("decode repair: %v", err)
	}
	rawImpact, ok := document["downtime"]
	if !ok {
		t.Fatal("completed repair does not expose a downtime impact snapshot")
	}

	var impact struct {
		StartedAt              time.Time     `json:"started_at"`
		EndedAt                time.Time     `json:"ended_at"`
		Duration               time.Duration `json:"duration"`
		AlternativeEquipmentID ID            `json:"alternative_equipment_id"`
		AffectedActivities     []string      `json:"affected_activities"`
		RecoveryNotification   string        `json:"recovery_notification"`
	}
	if err := json.Unmarshal(rawImpact, &impact); err != nil {
		t.Fatalf("decode downtime impact: %v", err)
	}
	if impact.StartedAt.IsZero() || impact.EndedAt.IsZero() {
		t.Fatalf("downtime boundaries are incomplete: start=%v end=%v", impact.StartedAt, impact.EndedAt)
	}
	if impact.EndedAt.Before(impact.StartedAt) {
		t.Fatalf("downtime ends before it starts: start=%v end=%v", impact.StartedAt, impact.EndedAt)
	}
	if impact.Duration != impact.EndedAt.Sub(impact.StartedAt) {
		t.Fatalf("duration %v does not match boundaries", impact.Duration)
	}
	if impact.RecoveryNotification != "pending" {
		t.Fatalf("recovery notification state = %q, want pending", impact.RecoveryNotification)
	}
	if impact.AffectedActivities == nil {
		t.Fatal("affected activities placeholder must be an explicit empty list")
	}
}
